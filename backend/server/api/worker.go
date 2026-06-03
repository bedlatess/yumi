package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dop251/goja"
	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
)

// WorkerLimits bounds a single yumi.worker.run invocation.
type WorkerLimits struct {
	Timeout      time.Duration // wall-clock cap (default 5s)
	MaxFetches   int           // max outbound fetches per run (default 8)
	FetchTimeout time.Duration // per-fetch timeout (default 4s)
	MaxBodyBytes int64         // cap on each fetch response body (default 256KB)
	AllowedHosts []string      // exact host or "*.example.com" suffix; nil = deny all
}

func defaultWorkerLimits() WorkerLimits {
	return WorkerLimits{
		Timeout:      5 * time.Second,
		MaxFetches:   8,
		FetchTimeout: 4 * time.Second,
		MaxBodyBytes: 256 * 1024,
		AllowedHosts: nil,
	}
}

// RunJSWorker executes a user-supplied script in a goja VM with a tenant
// namespace, hard wall-clock timeout, and a controlled `fetch` polyfill.
//
// `token` is optional; when supplied, KV operations are silently rewritten
// to live under the namespace "tenant:<token_id>:<key>", so two third-party
// tenants can never collide on keys nor read each other's data.
func RunJSWorker(script string, database *db.DB, token *model.Token, limits WorkerLimits) (interface{}, error) {
	result, _, err := runJSWorker(script, database, token, limits, nil)
	return result, err
}

// HTTPRequestPayload is the value injected as the `request` global when a
// trigger fires. Keep it pure data so goja sees a vanilla object.
type HTTPRequestPayload struct {
	Method     string            `json:"method"`
	Path       string            `json:"path"`
	Query      map[string]string `json:"query"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`        // raw body
	JSON       interface{}       `json:"json"`        // parsed body if JSON, else nil
	RemoteIP   string            `json:"remote_ip"`
	ReceivedAt int64             `json:"received_at"` // unix ms
}

// RunJSWorkerWithRequest is the same as RunJSWorker but exposes a `request`
// global to the script. Used by HTTP triggers; cron jobs pass nil.
func RunJSWorkerWithRequest(script string, database *db.DB, token *model.Token, limits WorkerLimits, req *HTTPRequestPayload) (interface{}, error) {
	result, _, err := runJSWorker(script, database, token, limits, req)
	return result, err
}

// RunJSWorkerWithLogs is the canonical entry point for callers that want
// the captured console output alongside the result. Cron scheduler, HTTP
// trigger handler, and yumi.worker.run all use this.
func RunJSWorkerWithLogs(script string, database *db.DB, token *model.Token, limits WorkerLimits, req *HTTPRequestPayload) (interface{}, string, error) {
	return runJSWorker(script, database, token, limits, req)
}

// runJSWorker is the shared core; returns (result, logs, err).
func runJSWorker(script string, database *db.DB, token *model.Token, limits WorkerLimits, req *HTTPRequestPayload) (interface{}, string, error) {
	if script == "" {
		return nil, "", errors.New("empty script")
	}
	if limits.Timeout <= 0 {
		limits = defaultWorkerLimits()
	}

	vm := goja.New()
	vm.SetParserOptions() // accept ES5+ parser defaults

	// --- console capture ---
	// Buffer up to 64KB of output; further writes are dropped silently so
	// a chatty script can't OOM the process or balloon the DB row.
	const logBudget = 64 * 1024
	var logBuf strings.Builder
	consoleWrite := func(level string, args []goja.Value) {
		if logBuf.Len() >= logBudget {
			return
		}
		var parts []string
		for _, a := range args {
			parts = append(parts, formatGojaValue(a))
		}
		line := "[" + level + "] " + strings.Join(parts, " ") + "\n"
		remaining := logBudget - logBuf.Len()
		if remaining <= 0 {
			return
		}
		if len(line) > remaining {
			line = line[:remaining-1] + "…\n"
		}
		logBuf.WriteString(line)
	}
	consoleObj := vm.NewObject()
	consoleObj.Set("log", func(call goja.FunctionCall) goja.Value { consoleWrite("log", call.Arguments); return goja.Undefined() })
	consoleObj.Set("info", func(call goja.FunctionCall) goja.Value { consoleWrite("info", call.Arguments); return goja.Undefined() })
	consoleObj.Set("warn", func(call goja.FunctionCall) goja.Value { consoleWrite("warn", call.Arguments); return goja.Undefined() })
	consoleObj.Set("error", func(call goja.FunctionCall) goja.Value { consoleWrite("error", call.Arguments); return goja.Undefined() })
	consoleObj.Set("debug", func(call goja.FunctionCall) goja.Value { consoleWrite("debug", call.Arguments); return goja.Undefined() })
	if err := vm.Set("console", consoleObj); err != nil {
		return nil, logBuf.String(), err
	}

	// --- Tenant-scoped KV ---
	// Legacy callers (no token) keep the global namespace for backwards compat.
	kvKey := func(key string) string {
		if token == nil || token.ID == 0 {
			return key
		}
		return fmt.Sprintf("tenant:%d:%s", token.ID, key)
	}

	yumiObj := vm.NewObject()
	if err := yumiObj.Set("kvGet", func(key string) (string, error) {
		return database.GetKV(kvKey(key))
	}); err != nil {
		return nil, logBuf.String(), err
	}
	if err := yumiObj.Set("kvSet", func(key, value string) error {
		return database.SetKV(kvKey(key), value)
	}); err != nil {
		return nil, logBuf.String(), err
	}
	if err := yumiObj.Set("kvDelete", func(key string) error {
		return database.DeleteKV(kvKey(key))
	}); err != nil {
		return nil, logBuf.String(), err
	}
	// kvList(prefix, limit?) returns the user-facing key suffixes (without
	// the tenant prefix), so callers see only their own namespace.
	if err := yumiObj.Set("kvList", func(call goja.FunctionCall) goja.Value {
		userPrefix := ""
		if len(call.Arguments) > 0 && !goja.IsUndefined(call.Argument(0)) {
			userPrefix = call.Argument(0).String()
		}
		limit := 100
		if len(call.Arguments) > 1 && !goja.IsUndefined(call.Argument(1)) {
			limit = int(call.Argument(1).ToInteger())
		}
		fullPrefix := kvKey(userPrefix)
		keys, err := database.ListKVByPrefix(fullPrefix, limit)
		if err != nil {
			return vm.ToValue(map[string]interface{}{"error": err.Error()})
		}
		stripPrefix := ""
		if token != nil && token.ID != 0 {
			stripPrefix = fmt.Sprintf("tenant:%d:", token.ID)
		}
		out := make([]string, 0, len(keys))
		for _, k := range keys {
			if stripPrefix != "" && strings.HasPrefix(k, stripPrefix) {
				out = append(out, strings.TrimPrefix(k, stripPrefix))
			} else {
				out = append(out, k)
			}
		}
		return vm.ToValue(out)
	}); err != nil {
		return nil, logBuf.String(), err
	}
	if err := yumiObj.Set("now", func() int64 {
		return time.Now().UnixMilli()
	}); err != nil {
		return nil, logBuf.String(), err
	}
	tokenInfo := vm.NewObject()
	if token != nil {
		tokenInfo.Set("id", token.ID)
		tokenInfo.Set("name", token.Name)
		tokenInfo.Set("type", token.Type)
	}
	if err := yumiObj.Set("token", tokenInfo); err != nil {
		return nil, logBuf.String(), err
	}

	// --- Controlled fetch ---
	// Synchronous, blocking, allow-list gated. Returns
	//   { ok: bool, status: int, headers: {...}, body: string, error?: string }
	fetchCount := 0
	httpClient := &http.Client{Timeout: limits.FetchTimeout}
	fetchFn := func(call goja.FunctionCall) goja.Value {
		if fetchCount >= limits.MaxFetches {
			return vm.ToValue(map[string]interface{}{"ok": false, "error": "fetch limit exceeded"})
		}
		fetchCount++

		if len(call.Arguments) == 0 {
			return vm.ToValue(map[string]interface{}{"ok": false, "error": "url required"})
		}
		rawURL := call.Argument(0).String()
		parsed, err := url.Parse(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return vm.ToValue(map[string]interface{}{"ok": false, "error": "invalid url"})
		}
		if !hostAllowed(parsed.Host, limits.AllowedHosts) {
			return vm.ToValue(map[string]interface{}{"ok": false, "error": "host not in allow-list"})
		}

		method := "GET"
		var body io.Reader
		var headers map[string]string
		if len(call.Arguments) > 1 {
			if obj := call.Argument(1).ToObject(vm); obj != nil {
				if m := obj.Get("method"); m != nil && !goja.IsUndefined(m) {
					method = strings.ToUpper(m.String())
				}
				if h := obj.Get("headers"); h != nil && !goja.IsUndefined(h) {
					if hObj := h.ToObject(vm); hObj != nil {
						headers = make(map[string]string)
						for _, k := range hObj.Keys() {
							headers[k] = hObj.Get(k).String()
						}
					}
				}
				if b := obj.Get("body"); b != nil && !goja.IsUndefined(b) {
					body = strings.NewReader(b.String())
				}
			}
		}

		req, err := http.NewRequestWithContext(context.Background(), method, rawURL, body)
		if err != nil {
			return vm.ToValue(map[string]interface{}{"ok": false, "error": err.Error()})
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			return vm.ToValue(map[string]interface{}{"ok": false, "error": err.Error()})
		}
		defer resp.Body.Close()

		limited := io.LimitReader(resp.Body, limits.MaxBodyBytes)
		raw, _ := io.ReadAll(limited)
		respHeaders := make(map[string]string, len(resp.Header))
		for k, v := range resp.Header {
			if len(v) > 0 {
				respHeaders[k] = v[0]
			}
		}
		return vm.ToValue(map[string]interface{}{
			"ok":      resp.StatusCode >= 200 && resp.StatusCode < 300,
			"status":  resp.StatusCode,
			"headers": respHeaders,
			"body":    string(raw),
		})
	}
	if err := yumiObj.Set("fetch", fetchFn); err != nil {
		return nil, logBuf.String(), err
	}

	if err := vm.Set("yumi", yumiObj); err != nil {
		return nil, logBuf.String(), err
	}

	// Inject a `request` global if this is an HTTP-triggered run. Cron
	// jobs leave `request` undefined.
	if req != nil {
		if err := vm.Set("request", req); err != nil {
			return nil, logBuf.String(), err
		}
	}

	// --- Wall-clock interrupt ---
	timer := time.AfterFunc(limits.Timeout, func() {
		vm.Interrupt(fmt.Errorf("worker timeout after %s", limits.Timeout))
	})
	defer timer.Stop()

	value, err := runWorkerSource(vm, script)
	if err != nil {
		return nil, logBuf.String(), err
	}
	exported := value.Export()
	// Round-trip through JSON to flatten goja-specific types into vanilla
	// Go values that gin can encode without surprise (Date, RegExp, etc).
	if exported != nil {
		raw, err := json.Marshal(exported)
		if err == nil {
			var clean interface{}
			if err := json.Unmarshal(raw, &clean); err == nil {
				return clean, logBuf.String(), nil
			}
		}
	}
	return exported, logBuf.String(), nil
}

// runWorkerSource supports both expression-style scripts and top-level
// `return ...;` scripts. goja rejects top-level return in Program mode, so
// we retry by wrapping the source in an IIFE only when direct execution fails.
func runWorkerSource(vm *goja.Runtime, source string) (goja.Value, error) {
	value, err := vm.RunString(source)
	if err == nil {
		return value, nil
	}
	wrapped, wrappedErr := vm.RunString("(function(){\n" + source + "\n})()")
	if wrappedErr == nil {
		return wrapped, nil
	}
	return value, err
}

// formatGojaValue renders one console argument for the captured log buffer.
// Objects/arrays go through JSON; primitives stringify directly.
func formatGojaValue(v goja.Value) string {
	if v == nil || goja.IsUndefined(v) {
		return "undefined"
	}
	if goja.IsNull(v) {
		return "null"
	}
	exported := v.Export()
	switch x := exported.(type) {
	case string:
		return x
	case nil:
		return "null"
	}
	if buf, err := json.Marshal(exported); err == nil {
		return string(buf)
	}
	return v.String()
}

func hostAllowed(host string, allow []string) bool {
	if host == "" {
		return false
	}
	if i := strings.Index(host, ":"); i >= 0 {
		host = host[:i]
	}
	host = strings.ToLower(host)
	for _, pattern := range allow {
		pattern = strings.ToLower(strings.TrimSpace(pattern))
		if pattern == "" {
			continue
		}
		if strings.HasPrefix(pattern, "*.") {
			suffix := pattern[1:] // ".example.com"
			if strings.HasSuffix(host, suffix) || host == suffix[1:] {
				return true
			}
			continue
		}
		if host == pattern {
			return true
		}
	}
	return false
}

// WorkerLimitsFromDB derives runtime limits from site_settings, so an
// admin can adjust the worker sandbox without redeploying. Settings keys:
//   - worker_timeout_ms       (int, default 5000)
//   - worker_max_fetches      (int, default 8)
//   - worker_fetch_timeout_ms (int, default 4000)
//   - worker_max_body_bytes   (int, default 262144)
//   - worker_allowed_hosts    (comma-separated host or *.suffix patterns)
func WorkerLimitsFromDB(database *db.DB) WorkerLimits {
	limits := defaultWorkerLimits()
	if v, err := database.GetSiteSetting("worker_timeout_ms"); err == nil && v != "" {
		if n := parsePositiveInt(v); n > 0 {
			limits.Timeout = time.Duration(n) * time.Millisecond
		}
	}
	if v, err := database.GetSiteSetting("worker_max_fetches"); err == nil && v != "" {
		if n := parsePositiveInt(v); n > 0 {
			limits.MaxFetches = n
		}
	}
	if v, err := database.GetSiteSetting("worker_fetch_timeout_ms"); err == nil && v != "" {
		if n := parsePositiveInt(v); n > 0 {
			limits.FetchTimeout = time.Duration(n) * time.Millisecond
		}
	}
	if v, err := database.GetSiteSetting("worker_max_body_bytes"); err == nil && v != "" {
		if n := parsePositiveInt(v); n > 0 {
			limits.MaxBodyBytes = int64(n)
		}
	}
	if v, err := database.GetSiteSetting("worker_allowed_hosts"); err == nil && v != "" {
		parts := strings.Split(v, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		limits.AllowedHosts = out
	}
	return limits
}

// workerLimitsFromSettings keeps the previous Handler-typed entry point as
// a thin shim over WorkerLimitsFromDB.
func workerLimitsFromSettings(h *Handler) WorkerLimits {
	return WorkerLimitsFromDB(h.db)
}

func parsePositiveInt(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
		if n > 1<<30 {
			return 0
		}
	}
	return n
}
