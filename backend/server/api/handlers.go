package api

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/yumi/server/auth"
	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
	pingsvc "github.com/yumi/server/ping"
	"github.com/yumi/server/webhook"
	ws2 "github.com/yumi/server/ws"
)

type Handler struct {
	db                 *db.DB
	auth               *auth.Service
	hub                *ws2.Hub
	pingService        *pingsvc.Service
	publisher          *webhook.Publisher
	scheduler          SchedulerInterface
	upgrader           websocket.Upgrader
	githubClientID     string
	githubClientSecret string
	googleClientID     string
	googleClientSecret string
	oauthRedirectBase  string
}

func NewHandler(database *db.DB, authSvc *auth.Service, hub *ws2.Hub, pingSvc *pingsvc.Service, publisher *webhook.Publisher, githubClientID, githubClientSecret, googleClientID, googleClientSecret, oauthRedirectBase string) *Handler {
	return &Handler{
		db:                 database,
		auth:               authSvc,
		hub:                hub,
		pingService:        pingSvc,
		publisher:          publisher,
		githubClientID:     githubClientID,
		githubClientSecret: githubClientSecret,
		googleClientID:     googleClientID,
		googleClientSecret: googleClientSecret,
		oauthRedirectBase:  oauthRedirectBase,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

// --- Auth ---

func (h *Handler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3,max=32"`
		Password string `json:"password" binding:"required,min=6,max=128"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.auth.Register(req.Username, req.Password)
	if err != nil {
		if err == auth.ErrUserExists {
			c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "registration failed"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := h.auth.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "username": req.Username})
}

func (h *Handler) ChangePassword(c *gin.Context) {
	username := c.GetString("username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6,max=128"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.auth.ChangePassword(username, req.OldPassword, req.NewPassword); err != nil {
		if err == auth.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to change password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password changed"})
}

// --- Users (admin) ---

func (h *Handler) ListUsers(c *gin.Context) {
	users, err := h.db.ListUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list users"})
		return
	}
	if users == nil {
		users = []model.User{}
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3,max=32"`
		Password string `json:"password" binding:"required,min=6,max=128"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.auth.Register(req.Username, req.Password)
	if err != nil {
		if err == auth.ErrUserExists {
			c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Prevent deleting yourself
	username := c.GetString("username")
	if u, err := h.db.GetUserByID(id); err == nil && u.Username == username {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot delete yourself"})
		return
	}

	// Prevent deleting the last admin
	count, _ := h.db.CountUsers()
	if count <= 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot delete the last user"})
		return
	}

	if err := h.db.DeleteUser(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user deleted"})
}

// --- Agents ---

func (h *Handler) ListAgents(c *gin.Context) {
	status := c.Query("status")
	group := c.Query("group")
	search := c.Query("search")
	tagList := c.QueryArray("tag")

	agents, err := h.db.ListAgentsFiltered(status, group, search, tagList)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list agents"})
		return
	}
	if agents == nil {
		agents = []model.Agent{}
	}

	type AgentWithMetric struct {
		model.Agent
		CPUPercent    float64 `json:"cpu_percent"`
		MemoryPercent float64 `json:"memory_percent"`
		DiskPercent   float64 `json:"disk_percent"`
		NetworkRx     uint64  `json:"network_rx"`
		NetworkTx     uint64  `json:"network_tx"`
		Uptime        uint64  `json:"uptime"`
		Load1         float64 `json:"load_1"`
		Load5         float64 `json:"load_5"`
		Load15        float64 `json:"load_15"`
	}
	agentIDs := make([]int64, 0, len(agents))
	for _, a := range agents {
		agentIDs = append(agentIDs, a.ID)
	}
	latestMetrics, err := h.db.GetLatestMetricsForAgents(agentIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list agents"})
		return
	}

	result := make([]AgentWithMetric, 0, len(agents))
	for _, a := range agents {
		awm := AgentWithMetric{Agent: a}
		if m := latestMetrics[a.ID]; m != nil {
			awm.CPUPercent = m.CPUPercent
			awm.MemoryPercent = m.MemoryPercent
			awm.DiskPercent = m.DiskPercent
			awm.NetworkRx = m.NetworkRx
			awm.NetworkTx = m.NetworkTx
			awm.Uptime = m.Uptime
			awm.Load1 = m.Load1
			awm.Load5 = m.Load5
			awm.Load15 = m.Load15
		}
		result = append(result, awm)
	}
	c.JSON(http.StatusOK, gin.H{"agents": result})
}

func (h *Handler) ListAgentGroups(c *gin.Context) {
	groups, err := h.db.ListAgentGroups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list agent groups"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"groups": groups})
}

func (h *Handler) GetAgent(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agent id"})
		return
	}
	agent, err := h.db.GetAgentByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"agent": agent})
}

func (h *Handler) UpdateAgent(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agent id"})
		return
	}

	var req struct {
		Name      string `json:"name"`
		Tags      string `json:"tags"`
		GroupName string `json:"group_name"`
		Notes     string `json:"notes"`
		Country   string `json:"country"`
		Region    string `json:"region"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agent, err := h.db.UpdateAgent(id, req.Name, req.Tags, req.GroupName, req.Notes, req.Country, req.Region)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"agent": agent})
}

func (h *Handler) DeleteAgent(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agent id"})
		return
	}
	if err := h.db.DeleteAgent(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete agent"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "agent deleted"})
}

// --- Metrics ---

func (h *Handler) GetLatestMetrics(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agent id"})
		return
	}
	metric, err := h.db.GetLatestMetric(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no metrics found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"metric": metric})
}

func (h *Handler) GetMetricsHistory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agent id"})
		return
	}
	limit := 100
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}
	metrics, err := h.db.GetMetricsHistory(id, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get metrics"})
		return
	}
	if metrics == nil {
		metrics = []model.Metric{}
	}
	c.JSON(http.StatusOK, gin.H{"metrics": metrics})
}

// --- Tokens ---

func (h *Handler) CreateToken(c *gin.Context) {
	var req struct {
		Name         string   `json:"name" binding:"required"`
		Type         string   `json:"type" binding:"required,oneof=full restricted"`
		ExpiresIn    int      `json:"expires_in"`
		Capabilities []string `json:"capabilities"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var expiresAt *time.Time
	if req.ExpiresIn > 0 {
		t := time.Now().Add(time.Duration(req.ExpiresIn) * time.Hour)
		expiresAt = &t
	}
	token, err := h.auth.GenerateAPITokenWithCaps(req.Name, req.Type, req.Capabilities, expiresAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create token"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"token": token})
}

// ListTokenCapabilities returns the catalogue of capability strings the dashboard
// can present when minting tokens. Mirrors auth.AllCapabilities.
func (h *Handler) ListTokenCapabilities(c *gin.Context) {
	caps := make([]gin.H, 0, len(auth.AllCapabilities))
	for _, name := range auth.AllCapabilities {
		caps = append(caps, gin.H{"name": name, "description": capabilityDescription(name)})
	}
	c.JSON(http.StatusOK, gin.H{"capabilities": caps})
}

func capabilityDescription(cap string) string {
	switch cap {
	case auth.CapAdmin:
		return "Full administrative access (implies every other capability)."
	case auth.CapAgentConnect:
		return "Connect a Yumi agent over /ws/agent."
	case auth.CapKVRead:
		return "Read entries from the Yumi key-value store."
	case auth.CapKVWrite:
		return "Write entries to the Yumi key-value store."
	case auth.CapMetricsRead:
		return "Read agent metric history."
	case auth.CapNodesRead:
		return "Read agents and node inventory."
	case auth.CapNodesWrite:
		return "Mutate agent metadata (name, tags, group, notes)."
	case auth.CapPingRead:
		return "Read ping targets, sources, and chart data."
	case auth.CapPingWrite:
		return "Create, update, or delete ping targets and sources."
	case auth.CapPublicRead:
		return "Read /api/public/* endpoints used by status pages and themes."
	case auth.CapSettingsRead:
		return "Read site-wide settings."
	case auth.CapSettingsWrite:
		return "Modify site-wide settings."
	case auth.CapTelegramRead:
		return "Read Telegram bot configurations and alert state."
	case auth.CapTelegramWrite:
		return "Manage Telegram bots, commands, and webhooks."
	case auth.CapThemeRead:
		return "Read theme manifests and options."
	case auth.CapThemeWrite:
		return "Install, activate, and configure themes."
	case auth.CapTokensRead:
		return "List API tokens."
	case auth.CapTokensWrite:
		return "Create or revoke API tokens."
	case auth.CapUsersRead:
		return "List dashboard users."
	case auth.CapUsersWrite:
		return "Create or delete dashboard users."
	case auth.CapWebhookWrite:
		return "Register outbound webhook subscriptions."
	case auth.CapWorkerRun:
		return "Execute sandboxed JavaScript via yumi.worker.run."
	}
	return ""
}

func (h *Handler) ListTokens(c *gin.Context) {
	tokens, err := h.db.ListTokens()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list tokens"})
		return
	}
	if tokens == nil {
		tokens = []model.Token{}
	}
	c.JSON(http.StatusOK, gin.H{"tokens": tokens})
}

func (h *Handler) DeleteToken(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid token id"})
		return
	}
	if err := h.db.DeleteToken(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "token deleted"})
}

// --- Public Status ---

func (h *Handler) PublicStatus(c *gin.Context) {
	agents, err := h.db.ListAgents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get status"})
		return
	}

	agentIDs := make([]int64, 0, len(agents))
	for _, a := range agents {
		agentIDs = append(agentIDs, a.ID)
	}
	latestMetrics, err := h.db.GetLatestMetricsForAgents(agentIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get status"})
		return
	}
	latestPings, err := h.db.GetLatestAgentPingsForAgents(agentIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get status"})
		return
	}

	pubAgents := make([]model.PublicAgent, 0, len(agents))
	for _, a := range agents {
		pa := model.PublicAgent{
			ID:        a.ID,
			UUID:      a.UUID,
			Name:      a.Name,
			Hostname:  a.Hostname,
			Status:    a.Status,
			OS:        a.OS,
			Arch:      a.Arch,
			Country:   a.Country,
			Region:    a.Region,
			LastSeen:  a.LastSeen.Format(time.RFC3339),
			Tags:      a.Tags,
			GroupName: a.GroupName,
		}
		if m := latestMetrics[a.ID]; m != nil {
			pa.CPUPercent = m.CPUPercent
			pa.MemoryPercent = m.MemoryPercent
			pa.MemoryTotal = m.MemoryTotal
			pa.MemoryUsed = m.MemoryUsed
			pa.DiskPercent = m.DiskPercent
			pa.DiskTotal = m.DiskTotal
			pa.DiskUsed = m.DiskUsed
			pa.NetworkRx = m.NetworkRx
			pa.NetworkTx = m.NetworkTx
			pa.Load1 = m.Load1
			pa.Load5 = m.Load5
			pa.Load15 = m.Load15
			pa.Uptime = m.Uptime
		}
		if p := latestPings[a.ID]; p != nil {
			pa.LatestRTT = p.Latency
			pa.LatestPingID = p.TargetID
		}
		pubAgents = append(pubAgents, pa)
	}
	c.JSON(http.StatusOK, gin.H{"status": model.PublicStatus{Agents: pubAgents}})
}

// --- System Stats ---

func (h *Handler) SystemStats(c *gin.Context) {
	stats, err := h.db.GetSystemStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// --- Site Settings ---

func (h *Handler) GetSiteSettings(c *gin.Context) {
	settings, err := h.db.GetSiteSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get site settings"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"settings": settings})
}

func (h *Handler) UpdateSiteSettings(c *gin.Context) {
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.db.UpdateSiteSettings(req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update settings"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "settings updated"})
}

func (h *Handler) PublicSiteSettings(c *gin.Context) {
	settings, err := h.db.GetSiteSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get settings"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"settings": settings})
}

func (h *Handler) ServerInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"name":    "Yumi Server",
		"version": "1.0.0",
	})
}

// --- Public Ping ---

func (h *Handler) PublicPingCheck(c *gin.Context) {
	host := c.Query("host")
	portStr := c.DefaultQuery("port", "443")
	if host == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "host parameter is required"})
		return
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid port"})
		return
	}

	timeoutSec := 5
	if t := c.Query("timeout"); t != "" {
		if parsed, err := strconv.Atoi(t); err == nil && parsed > 0 && parsed <= 30 {
			timeoutSec = parsed
		}
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	start := time.Now()
	conn, dialErr := net.DialTimeout("tcp", addr, time.Duration(timeoutSec)*time.Second)
	if dialErr != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "error": dialErr.Error(), "latency": 0})
		return
	}
	conn.Close()
	latency := float64(time.Since(start).Microseconds()) / 1000.0
	c.JSON(http.StatusOK, gin.H{"success": true, "latency": latency, "host": host, "port": port})
}

// PublicListPingTargets returns all configured ping targets (safe for public view)
func (h *Handler) PublicListPingTargets(c *gin.Context) {
	targets, err := h.db.ListPingTargets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list ping targets"})
		return
	}
	if targets == nil {
		targets = []model.PingTarget{}
	}
	// Strip sensitive fields for public view — only keep id, name, host, type, status, sources
	type PublicPingTarget struct {
		ID      int64              `json:"id"`
		Name    string             `json:"name"`
		Status  string             `json:"status"`
		Sources []model.PingSource `json:"sources"`
	}
	result := make([]PublicPingTarget, len(targets))
	for i, t := range targets {
		result[i] = PublicPingTarget{
			ID:      t.ID,
			Name:    t.Name,
			Status:  t.Status,
			Sources: t.Sources,
		}
	}
	c.JSON(http.StatusOK, gin.H{"targets": result})
}

func (h *Handler) PublicNodePingStatus(c *gin.Context) {
	agentIDStr := c.Query("agent_id")
	if agentIDStr == "" {
		agentIDStr = c.Query("node_id")
	}
	if agentIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agent_id parameter is required"})
		return
	}
	agentID, err := strconv.ParseInt(agentIDStr, 10, 64)
	if err != nil || agentID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agent_id"})
		return
	}

	statuses, err := h.db.GetNodePingTargetStatuses(agentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get node ping status"})
		return
	}
	if statuses == nil {
		statuses = []model.NodePingTargetStatus{}
	}
	c.JSON(http.StatusOK, gin.H{"agent_id": agentID, "targets": statuses})
}

// PublicPingChart returns ping chart data for a given target_id (public, restricted token)
func (h *Handler) PublicPingChart(c *gin.Context) {
	targetIDStr := c.Query("target_id")
	if targetIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "target_id parameter is required"})
		return
	}
	targetID, err := strconv.ParseInt(targetIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target_id"})
		return
	}

	target, err := h.db.GetPingTarget(targetID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"target": nil, "points": []model.PingChartPoint{}})
		return
	}

	minutes := 60
	if m := c.Query("minutes"); m != "" {
		if parsed, err := strconv.Atoi(m); err == nil && parsed > 0 && parsed <= 1440 {
			minutes = parsed
		}
	}
	limit := 300
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}

	agentID := int64(0)
	if aID := c.Query("agent_id"); aID != "" {
		if parsed, err := strconv.ParseInt(aID, 10, 64); err == nil && parsed > 0 {
			agentID = parsed
		}
	}
	// Also accept agent_host to resolve to agent_id
	if agentID == 0 {
		if hostname := c.Query("agent_host"); hostname != "" {
			if agent, err := h.db.GetAgentByHostname(hostname); err == nil {
				agentID = agent.ID
			}
		}
	}

	points, err := h.db.GetPingChartData(target.ID, agentID, minutes, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get chart data"})
		return
	}
	if points == nil {
		points = []model.PingChartPoint{}
	}

	c.JSON(http.StatusOK, gin.H{
		"target": gin.H{
			"id":      target.ID,
			"name":    target.Name,
			"status":  target.Status,
			"sources": target.Sources,
		},
		"points": points,
	})
}

// --- Ping Targets ---

func (h *Handler) ListPingTargets(c *gin.Context) {
	targets, err := h.db.ListPingTargets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list ping targets"})
		return
	}
	if targets == nil {
		targets = []model.PingTarget{}
	}
	c.JSON(http.StatusOK, gin.H{"targets": targets})
}

func (h *Handler) CreatePingTarget(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Host     string `json:"host" binding:"required"`
		Port     int    `json:"port"`
		Type     string `json:"type" binding:"required,oneof=tcp icmp"`
		Interval int    `json:"interval"`
		Timeout  int    `json:"timeout"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Interval <= 0 {
		req.Interval = 60
	}
	if req.Timeout <= 0 {
		req.Timeout = 5
	}
	if req.Type == "tcp" && req.Port <= 0 {
		req.Port = 80
	}

	target, err := h.db.CreatePingTarget(req.Name, req.Host, req.Type, req.Port, req.Interval, req.Timeout)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create ping target"})
		return
	}
	h.hub.BroadcastPingTargets()
	c.JSON(http.StatusCreated, gin.H{"target": target})
}

func (h *Handler) UpdatePingTarget(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target id"})
		return
	}

	var req struct {
		Name     string `json:"name" binding:"required"`
		Host     string `json:"host" binding:"required"`
		Port     int    `json:"port"`
		Type     string `json:"type" binding:"required,oneof=tcp icmp"`
		Interval int    `json:"interval"`
		Timeout  int    `json:"timeout"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Interval <= 0 {
		req.Interval = 60
	}
	if req.Timeout <= 0 {
		req.Timeout = 5
	}

	target, err := h.db.UpdatePingTarget(id, req.Name, req.Host, req.Type, req.Port, req.Interval, req.Timeout)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ping target not found"})
		return
	}
	h.hub.BroadcastPingTargets()
	c.JSON(http.StatusOK, gin.H{"target": target})
}

func (h *Handler) DeletePingTarget(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target id"})
		return
	}
	if err := h.db.DeletePingTarget(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete ping target"})
		return
	}
	h.hub.BroadcastPingTargets()
	c.JSON(http.StatusOK, gin.H{"message": "ping target deleted"})
}

func (h *Handler) GetPingResults(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target id"})
		return
	}
	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	results, err := h.db.GetPingResults(id, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get ping results"})
		return
	}
	if results == nil {
		results = []model.PingResult{}
	}
	c.JSON(http.StatusOK, gin.H{"results": results})
}

func (h *Handler) CheckPingTarget(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target id"})
		return
	}
	result, err := h.pingService.CheckNow(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"result": result})
}

// --- Ping Sources ---

func (h *Handler) CreatePingSource(c *gin.Context) {
	targetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target id"})
		return
	}
	var req struct {
		Name   string `json:"name" binding:"required"`
		Region string `json:"region"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	source, err := h.db.CreatePingSource(targetID, req.Name, req.Region)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create ping source"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"source": source})
}

func (h *Handler) DeletePingSource(c *gin.Context) {
	sourceID, err := strconv.ParseInt(c.Param("sid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid source id"})
		return
	}
	if err := h.db.DeletePingSource(sourceID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete ping source"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ping source deleted"})
}

// --- Ping Chart Data ---

func (h *Handler) GetPingChartData(c *gin.Context) {
	targetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target id"})
		return
	}
	limit := 200
	minutes := 15
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}
	if m := c.Query("minutes"); m != "" {
		if parsed, err := strconv.Atoi(m); err == nil && parsed > 0 && parsed <= 1440 {
			minutes = parsed
		}
	}
	points, err := h.db.GetPingChartData(targetID, 0, minutes, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get chart data"})
		return
	}
	if points == nil {
		points = []model.PingChartPoint{}
	}
	c.JSON(http.StatusOK, gin.H{"points": points})
}

// --- WebSocket Agent ---

func (h *Handler) WSAgent(c *gin.Context) {
	tokenStr := c.Query("token")
	if tokenStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
		return
	}
	tokenObj, err := h.auth.ValidateAPIToken(tokenStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}
	// Legacy "full" tokens implicitly have agent:connect; new fine-grained
	// tokens must carry it explicitly.
	if !(tokenObj.Type == "full" || tokenObj.HasCapability(auth.CapAgentConnect)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "token missing agent:connect capability"})
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	var helloMsg model.WSMessage
	if err := conn.ReadJSON(&helloMsg); err != nil || helloMsg.Type != model.WSTypeAgentHello {
		conn.Close()
		return
	}

	payloadBytes, _ := json.Marshal(helloMsg.Payload)
	var agentInfo model.AgentInfo
	if err := json.Unmarshal(payloadBytes, &agentInfo); err != nil {
		conn.Close()
		return
	}

	clientIP := c.ClientIP()
	agent, err := h.db.UpsertAgent(&agentInfo, clientIP)
	if err != nil {
		conn.Close()
		return
	}

	ac := &ws2.AgentConn{
		ID:       agent.ID,
		Hostname: agentInfo.Hostname,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Hub:      h.hub,
	}

	okMsg, _ := json.Marshal(model.WSMessage{Type: model.WSTypeAuthOK, Payload: gin.H{"agent_id": agent.ID}})
	conn.WriteMessage(websocket.TextMessage, okMsg)

	go ac.WritePump()
	h.hub.AddAgent(ac)
	ac.ReadPump()
}

// --- WebSocket Public ---

func (h *Handler) WSPublic(c *gin.Context) {
	tokenStr := c.Query("token")
	if tokenStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
		return
	}
	token, err := h.auth.ValidateAPIToken(tokenStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}
	_ = token

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	pc := &ws2.PublicConn{
		Conn: conn,
		Send: make(chan []byte, 256),
		Hub:  h.hub,
	}

	h.hub.AddPublic(pc)
	h.hub.BroadcastPublicStatus()

	go pc.WritePump()
	pc.ReadPump()
}
