package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/model"
)

const triggerMaxBodyBytes = 256 * 1024
const triggerSlugMaxLen = 64

// --- Public trigger execution: POST/GET /api/triggers/:slug ---

func (h *Handler) ExecuteWorkerTrigger(c *gin.Context) {
	slug := c.Param("slug")
	if !validSlug(slug) {
		c.JSON(http.StatusNotFound, gin.H{"error": "trigger not found"})
		return
	}
	t, err := h.db.GetWorkerTriggerBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "trigger not found"})
		return
	}
	if !t.Enabled {
		c.JSON(http.StatusForbidden, gin.H{"error": "trigger disabled"})
		return
	}
	if !triggerAllowsMethod(t.Methods, c.Request.Method) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
		return
	}

	body, _ := io.ReadAll(io.LimitReader(c.Request.Body, triggerMaxBodyBytes))

	// Optional HMAC verification: when secret is set, require a matching
	// X-Yumi-Signature header. Constant-time compare.
	if t.Secret != "" {
		sig := c.GetHeader("X-Yumi-Signature")
		if !verifyTriggerSignature(t.Secret, body, sig) {
			h.recordTriggerCall(t, c, time.Now(), 0, http.StatusUnauthorized, "denied", "invalid signature")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
			return
		}
	}

	payload := buildTriggerPayload(c, body)

	// Owner token controls KV namespace + capability scope. A trigger with
	// no token is rejected — we won't run scripts in the global namespace
	// against arbitrary public callers.
	var owner *model.Token
	if t.TokenID > 0 {
		owner, _ = h.db.GetTokenByID(t.TokenID)
	}
	if owner == nil {
		h.recordTriggerCall(t, c, time.Now(), 0, http.StatusInternalServerError, "error", "trigger has no owning token")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "trigger misconfigured: no owning token"})
		return
	}

	limits := WorkerLimitsFromDB(h.db)
	if t.Timeout > 0 {
		limits.Timeout = time.Duration(t.Timeout) * time.Second
	}

	startedAt := time.Now()
	result, logs, err := RunJSWorkerWithLogs(t.Script, h.db, owner, limits, payload)
	durationMs := time.Since(startedAt).Milliseconds()

	if err != nil {
		status := "error"
		msg := err.Error()
		if strings.Contains(msg, "timeout") || strings.Contains(msg, "interrupted") {
			status = "timeout"
		}
		_ = h.db.MarkWorkerTriggerCall(t.ID, status, msg)
		_ = h.db.InsertWorkerTriggerCall(&model.WorkerTriggerCall{
			TriggerID: t.ID, StartedAt: startedAt, DurationMs: durationMs,
			Method: c.Request.Method, StatusCode: http.StatusInternalServerError,
			RemoteIP: c.ClientIP(), Status: status, Error: msg, Logs: logs,
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
		return
	}

	_ = h.db.MarkWorkerTriggerCall(t.ID, "ok", "")
	_ = h.db.InsertWorkerTriggerCall(&model.WorkerTriggerCall{
		TriggerID: t.ID, StartedAt: startedAt, DurationMs: durationMs,
		Method: c.Request.Method, StatusCode: http.StatusOK,
		RemoteIP: c.ClientIP(), Status: "ok", Logs: logs,
	})
	// If the script returned nothing, send {ok:true}; otherwise send the value.
	if result == nil {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) recordTriggerCall(t *model.WorkerTrigger, c *gin.Context, startedAt time.Time, durationMs int64, statusCode int, status, errMsg string) {
	_ = h.db.MarkWorkerTriggerCall(t.ID, status, errMsg)
	_ = h.db.InsertWorkerTriggerCall(&model.WorkerTriggerCall{
		TriggerID: t.ID, StartedAt: startedAt, DurationMs: durationMs,
		Method: c.Request.Method, StatusCode: statusCode,
		RemoteIP: c.ClientIP(), Status: status, Error: errMsg,
	})
}

func buildTriggerPayload(c *gin.Context, body []byte) *HTTPRequestPayload {
	query := make(map[string]string, len(c.Request.URL.Query()))
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			query[k] = v[0]
		}
	}
	headers := make(map[string]string, len(c.Request.Header))
	for k, v := range c.Request.Header {
		if len(v) == 0 {
			continue
		}
		// Drop the signature header to avoid surprises if scripts log headers.
		lower := strings.ToLower(k)
		if lower == "x-yumi-signature" || lower == "authorization" || lower == "cookie" {
			continue
		}
		headers[k] = v[0]
	}
	bodyStr := string(body)
	var parsed interface{}
	if len(body) > 0 {
		ct := strings.ToLower(c.GetHeader("Content-Type"))
		if strings.HasPrefix(ct, "application/json") {
			_ = json.Unmarshal(body, &parsed)
		}
	}
	return &HTTPRequestPayload{
		Method:     c.Request.Method,
		Path:       c.Request.URL.Path,
		Query:      query,
		Headers:    headers,
		Body:       bodyStr,
		JSON:       parsed,
		RemoteIP:   c.ClientIP(),
		ReceivedAt: time.Now().UnixMilli(),
	}
}

func verifyTriggerSignature(secret string, body []byte, header string) bool {
	if header == "" {
		return false
	}
	expected := strings.TrimPrefix(strings.TrimSpace(header), "sha256=")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	if len(expected) != len(want) {
		return false
	}
	return hmac.Equal([]byte(expected), []byte(want))
}

func triggerAllowsMethod(methods, m string) bool {
	if methods == "" {
		return m == "POST"
	}
	for _, raw := range strings.Split(methods, ",") {
		if strings.EqualFold(strings.TrimSpace(raw), m) {
			return true
		}
	}
	return false
}

func validSlug(s string) bool {
	if s == "" || len(s) > triggerSlugMaxLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_') {
			return false
		}
	}
	return true
}

// --- Admin CRUD: /api/worker/triggers (JWT) ---

func (h *Handler) ListWorkerTriggers(c *gin.Context) {
	triggers, err := h.db.ListWorkerTriggers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	for i := range triggers {
		triggers[i].Secret = ""
	}
	c.JSON(http.StatusOK, gin.H{"triggers": triggers})
}

func (h *Handler) CreateWorkerTrigger(c *gin.Context) {
	var req struct {
		Slug    string `json:"slug" binding:"required"`
		Name    string `json:"name" binding:"required"`
		Script  string `json:"script" binding:"required"`
		TokenID int64  `json:"token_id" binding:"required"`
		Enabled *bool  `json:"enabled"`
		Methods string `json:"methods"`
		Timeout int    `json:"timeout"`
		Sign    bool   `json:"sign"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !validSlug(req.Slug) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug must be lowercase alphanumeric, dash, or underscore"})
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	methods := req.Methods
	if methods == "" {
		methods = "POST"
	}
	secret := ""
	if req.Sign {
		secret = newTriggerSecret()
	}
	t, err := h.db.CreateWorkerTrigger(req.Slug, req.Name, req.Script, req.TokenID, enabled, methods, secret, req.Timeout)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	resp := gin.H{"trigger": t}
	if secret != "" {
		resp["secret"] = secret
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) UpdateWorkerTrigger(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Name    string `json:"name" binding:"required"`
		Script  string `json:"script" binding:"required"`
		Enabled *bool  `json:"enabled"`
		Methods string `json:"methods"`
		Timeout int    `json:"timeout"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	methods := req.Methods
	if methods == "" {
		methods = "POST"
	}
	t, err := h.db.UpdateWorkerTrigger(id, req.Name, req.Script, enabled, methods, req.Timeout)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "trigger not found"})
		return
	}
	t.Secret = ""
	c.JSON(http.StatusOK, gin.H{"trigger": t})
}

func (h *Handler) DeleteWorkerTrigger(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.db.DeleteWorkerTrigger(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) RotateWorkerTriggerSecret(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Sign bool `json:"sign"`
	}
	_ = c.ShouldBindJSON(&req)
	secret := ""
	if req.Sign {
		secret = newTriggerSecret()
	}
	t, err := h.db.RotateWorkerTriggerSecret(id, secret)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "trigger not found"})
		return
	}
	t.Secret = ""
	resp := gin.H{"trigger": t}
	if secret != "" {
		resp["secret"] = secret
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListWorkerTriggerCalls(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	limit := 100
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	calls, err := h.db.ListWorkerTriggerCalls(id, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list calls"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"calls": calls})
}

func newTriggerSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return "trig_" + hex.EncodeToString(b)
}

// ServeWorkerTypings serves the bundled .d.ts so script authors can drop
// it next to their file and get IDE completion. Public, no auth.
func (h *Handler) ServeWorkerTypings(c *gin.Context) {
	c.Header("Content-Type", "application/typescript; charset=utf-8")
	c.Header("Content-Disposition", "inline; filename=\"yumi.d.ts\"")
	c.Header("Cache-Control", "public, max-age=300")
	c.String(http.StatusOK, WorkerSDKTypings)
}
