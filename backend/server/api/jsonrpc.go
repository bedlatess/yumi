package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/auth"
	"github.com/yumi/server/model"
)

type YumiError string

const (
	ParseError         YumiError = "ParseError"
	SerializationError YumiError = "SerializationError"
	IoError            YumiError = "IoError"
	PermissionDenied   YumiError = "PermissionDenied"
	DatabaseError      YumiError = "DatabaseError"
	InvalidInput       YumiError = "InvalidInput"
	MethodNotFound     YumiError = "MethodNotFound"
	Other              YumiError = "Other"
)

var yumiErrorCodes = map[YumiError]int{
	ParseError:         101,
	SerializationError: 101,
	IoError:            101,
	PermissionDenied:   102,
	DatabaseError:      103,
	InvalidInput:       108,
	MethodNotFound:     999,
	Other:              999,
}

type JsonRpcRequest struct {
	JsonRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      interface{}     `json:"id,omitempty"`
}

type KVSetParams struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type KVGetParams struct {
	Key string `json:"key"`
}

type WorkerRunParams struct {
	Script string `json:"script"`
}

var generatedServerUUID = generateServerUUID()

func writeJSONRPCError(c *gin.Context, id interface{}, errType YumiError, message string) {
	code, ok := yumiErrorCodes[errType]
	if !ok {
		code = yumiErrorCodes[Other]
	}

	c.JSON(http.StatusOK, gin.H{
		"jsonrpc": "2.0",
		"error": gin.H{
			"code":    code,
			"message": message,
		},
		"id": id,
	})
}

func (h *Handler) RequireJSONRPCToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := ""
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		}
		if tokenStr == "" {
			tokenStr = c.Query("token")
		}
		if tokenStr == "" {
			writeJSONRPCError(c, nil, PermissionDenied, "Permission denied: missing token")
			c.Abort()
			return
		}

		token, err := h.auth.ValidateAPIToken(tokenStr)
		if err != nil {
			writeJSONRPCError(c, nil, PermissionDenied, "Permission denied: invalid or expired token")
			c.Abort()
			return
		}

		c.Set("token_info", token)
		c.Set("token_obj", token)
		c.Next()
	}
}

func (h *Handler) HandleJSONRPCFallback(c *gin.Context) {
	var req JsonRpcRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeJSONRPCError(c, nil, ParseError, "Parse error: invalid JSON-RPC request body")
		return
	}

	if req.JsonRPC != "2.0" || req.Method == "" {
		writeJSONRPCError(c, req.ID, InvalidInput, "Invalid input: expected JSON-RPC 2.0 request")
		return
	}

	tokenObj, ok := c.Get("token_obj")
	if !ok {
		writeJSONRPCError(c, req.ID, PermissionDenied, "Permission denied: missing token context")
		return
	}
	token, ok := tokenObj.(*model.Token)
	if !ok {
		writeJSONRPCError(c, req.ID, PermissionDenied, "Permission denied: invalid token context")
		return
	}
	if !hasJSONRPCCapability(token, req.Method) {
		writeJSONRPCError(c, req.ID, PermissionDenied, "Permission denied: insufficient capability")
		return
	}

	switch req.Method {
	case "yumi.server.hello":
		c.JSON(http.StatusOK, gin.H{
			"jsonrpc": "2.0",
			"result": gin.H{
				"server_uuid": autoServerUUID(),
				"version":     "v1.0",
			},
			"id": req.ID,
		})

	case "yumi.nodes.list":
		agents, err := h.db.ListAgents()
		if err != nil {
			writeJSONRPCError(c, req.ID, DatabaseError, "Database error: "+err.Error())
			return
		}
		ids := make([]int64, 0, len(agents))
		for _, a := range agents {
			ids = append(ids, a.ID)
		}
		latest, _ := h.db.GetLatestMetricsForAgents(ids)
		nodes := make([]gin.H, 0, len(agents))
		for _, a := range agents {
			node := gin.H{
				"id": a.ID, "uuid": a.UUID, "name": a.Name, "hostname": a.Hostname,
				"status": a.Status, "os": a.OS, "arch": a.Arch,
				"country": a.Country, "region": a.Region,
				"group": a.GroupName, "tags": a.Tags, "last_seen": a.LastSeen,
			}
			if m := latest[a.ID]; m != nil {
				node["metrics"] = gin.H{
					"cpu_percent": m.CPUPercent, "memory_percent": m.MemoryPercent,
					"disk_percent": m.DiskPercent, "network_rx": m.NetworkRx, "network_tx": m.NetworkTx,
					"uptime": m.Uptime, "load_1": m.Load1, "load_5": m.Load5, "load_15": m.Load15,
				}
			}
			nodes = append(nodes, node)
		}
		c.JSON(http.StatusOK, gin.H{"jsonrpc": "2.0", "result": gin.H{"nodes": nodes}, "id": req.ID})

	case "yumi.nodes.metrics":
		var params struct {
			AgentID int64 `json:"agent_id"`
			Limit   int   `json:"limit"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.AgentID <= 0 {
			writeJSONRPCError(c, req.ID, InvalidInput, "Invalid input: expected params {\"agent_id\":N,\"limit\":N}")
			return
		}
		if params.Limit <= 0 || params.Limit > 1000 {
			params.Limit = 100
		}
		metrics, err := h.db.GetMetricsHistory(params.AgentID, params.Limit)
		if err != nil {
			writeJSONRPCError(c, req.ID, DatabaseError, "Database error: "+err.Error())
			return
		}
		c.JSON(http.StatusOK, gin.H{"jsonrpc": "2.0", "result": gin.H{"agent_id": params.AgentID, "metrics": metrics}, "id": req.ID})

	case "yumi.ping.list":
		targets, err := h.db.ListPingTargets()
		if err != nil {
			writeJSONRPCError(c, req.ID, DatabaseError, "Database error: "+err.Error())
			return
		}
		c.JSON(http.StatusOK, gin.H{"jsonrpc": "2.0", "result": gin.H{"targets": targets}, "id": req.ID})

	case "yumi.ping.results":
		var params struct {
			TargetID int64 `json:"target_id"`
			Limit    int   `json:"limit"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.TargetID <= 0 {
			writeJSONRPCError(c, req.ID, InvalidInput, "Invalid input: expected params {\"target_id\":N,\"limit\":N}")
			return
		}
		if params.Limit <= 0 || params.Limit > 500 {
			params.Limit = 50
		}
		results, err := h.db.GetPingResults(params.TargetID, params.Limit)
		if err != nil {
			writeJSONRPCError(c, req.ID, DatabaseError, "Database error: "+err.Error())
			return
		}
		c.JSON(http.StatusOK, gin.H{"jsonrpc": "2.0", "result": gin.H{"target_id": params.TargetID, "results": results}, "id": req.ID})

	case "yumi.kv.set":
		var params KVSetParams
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Key == "" {
			writeJSONRPCError(c, req.ID, InvalidInput, "Invalid input: expected params {\"key\":\"...\",\"value\":\"...\"}")
			return
		}

		if err := h.db.SetKV(params.Key, params.Value); err != nil {
			writeJSONRPCError(c, req.ID, DatabaseError, "Database error: "+err.Error())
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"jsonrpc": "2.0",
			"result":  "success",
			"id":      req.ID,
		})

	case "yumi.kv.get":
		var params KVGetParams
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Key == "" {
			writeJSONRPCError(c, req.ID, InvalidInput, "Invalid input: expected params {\"key\":\"...\"}")
			return
		}

		value, err := h.db.GetKV(params.Key)
		if err != nil {
			writeJSONRPCError(c, req.ID, DatabaseError, "Database error: "+err.Error())
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"jsonrpc": "2.0",
			"result": gin.H{
				"key":   params.Key,
				"value": value,
			},
			"id": req.ID,
		})

	case "yumi.worker.run":
		var params WorkerRunParams
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Script == "" {
			writeJSONRPCError(c, req.ID, InvalidInput, "Invalid input: expected params {\"script\":\"...\"}")
			return
		}

		limits := workerLimitsFromSettings(h)
		result, logs, err := RunJSWorkerWithLogs(params.Script, h.db, token, limits, nil)
		if err != nil {
			writeJSONRPCError(c, req.ID, Other, "Worker error: "+err.Error())
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"jsonrpc": "2.0",
			"result": gin.H{
				"value": result,
				"logs":  logs,
			},
			"id": req.ID,
		})

	default:
		writeJSONRPCError(c, req.ID, MethodNotFound, "Method not found: "+req.Method)
	}
}

// RPCMethodDescriptor lists one method exposed by /api/v1/rpc together with
// the capability it requires. Sourced from rpcMethodCatalogue and surfaced
// at GET /api/v1/rpc/methods so third-party SDKs can introspect.
type RPCMethodDescriptor struct {
	Method      string `json:"method"`
	Capability  string `json:"capability,omitempty"`
	Description string `json:"description"`
	Available   bool   `json:"available"`
}

func rpcMethodCatalogue() []struct {
	Method      string
	Capability  string
	Description string
} {
	return []struct {
		Method      string
		Capability  string
		Description string
	}{
		{"yumi.server.hello", "", "Health check; returns server UUID and API version."},
		{"yumi.kv.get", auth.CapKVRead, "Read a key from the tenant KV namespace."},
		{"yumi.kv.set", auth.CapKVWrite, "Write a key to the tenant KV namespace."},
		{"yumi.worker.run", auth.CapWorkerRun, "Execute a sandboxed JavaScript script."},
		{"yumi.nodes.list", auth.CapNodesRead, "List monitored agents with latest metrics."},
		{"yumi.nodes.metrics", auth.CapMetricsRead, "Return metric history for one agent."},
		{"yumi.ping.list", auth.CapPingRead, "List configured ping targets."},
		{"yumi.ping.results", auth.CapPingRead, "List recent results for one ping target."},
	}
}

// RPCMethods returns the catalogue annotated with whether the calling
// token can use each method. Useful for SDK code-gen / dashboard hints.
func (h *Handler) RPCMethods(c *gin.Context) {
	tokenObj, _ := c.Get("token_obj")
	token, _ := tokenObj.(*model.Token)
	cat := rpcMethodCatalogue()
	out := make([]RPCMethodDescriptor, 0, len(cat))
	for _, m := range cat {
		available := true
		if token != nil && m.Capability != "" {
			available = token.HasCapability(m.Capability)
		}
		out = append(out, RPCMethodDescriptor{
			Method:      m.Method,
			Capability:  m.Capability,
			Description: m.Description,
			Available:   available,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"jsonrpc_version": "2.0",
		"server_uuid":     autoServerUUID(),
		"methods":         out,
	})
}

func hasJSONRPCCapability(token *model.Token, method string) bool {
	switch method {
	case "yumi.server.hello":
		return true
	case "yumi.kv.get":
		return token.HasCapability(auth.CapKVRead)
	case "yumi.kv.set":
		return token.HasCapability(auth.CapKVWrite)
	case "yumi.worker.run":
		return token.HasCapability(auth.CapWorkerRun)
	case "yumi.nodes.list":
		return token.HasCapability(auth.CapNodesRead) || token.HasCapability(auth.CapPublicRead)
	case "yumi.nodes.metrics":
		return token.HasCapability(auth.CapMetricsRead) || token.HasCapability(auth.CapNodesRead) || token.HasCapability(auth.CapPublicRead)
	case "yumi.ping.list":
		return token.HasCapability(auth.CapPingRead) || token.HasCapability(auth.CapPublicRead)
	case "yumi.ping.results":
		return token.HasCapability(auth.CapPingRead) || token.HasCapability(auth.CapPublicRead)
	default:
		// Unknown method: require admin so we never accidentally expose new methods.
		return token.HasCapability(auth.CapAdmin)
	}
}

func autoServerUUID() string {
	return generatedServerUUID
}

func generateServerUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err == nil {
		return hex.EncodeToString(b)
	}
	return hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))
}
