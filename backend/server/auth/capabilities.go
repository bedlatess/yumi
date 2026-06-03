package auth

import "github.com/yumi/server/model"

// Capability strings used across REST, JSON-RPC, and WebSocket auth.
//
// Match rules (see model.Token.HasCapability):
//   - exact match
//   - "admin" grants everything
//   - "ns:*" matches any "ns:<verb>" (namespace wildcard)
//
// Granularity is intentionally coarse-but-namespaced so third-party
// integrations can be issued the smallest viable scope while still being
// human-readable in the dashboard.
const (
	CapAdmin = "admin"

	CapNodesRead   = "nodes:read"
	CapNodesWrite  = "nodes:write"
	CapMetricsRead = "metrics:read"

	CapPingRead  = "ping:read"
	CapPingWrite = "ping:write"

	CapTokensRead  = "tokens:read"
	CapTokensWrite = "tokens:write"

	CapUsersRead  = "users:read"
	CapUsersWrite = "users:write"

	CapThemeRead  = "theme:read"
	CapThemeWrite = "theme:write"

	CapSettingsRead  = "settings:read"
	CapSettingsWrite = "settings:write"

	CapTelegramRead  = "telegram:read"
	CapTelegramWrite = "telegram:write"

	CapKVRead  = "kv:read"
	CapKVWrite = "kv:write"

	CapWorkerRun    = "worker:run"
	CapWebhookWrite = "webhook:write"

	// CapPublicRead grants access to the read-only /api/public/* endpoints
	// surfaced for status pages and third-party themes.
	CapPublicRead = "public:read"

	// CapAgentConnect authorizes a WebSocket agent connection (/ws/agent).
	// Previously this was implicitly granted by token.Type == "full".
	CapAgentConnect = "agent:connect"
)

// AllCapabilities is the canonical, sorted list shown in the token-creation UI.
var AllCapabilities = []string{
	CapAdmin,
	CapAgentConnect,
	CapKVRead, CapKVWrite,
	CapMetricsRead,
	CapNodesRead, CapNodesWrite,
	CapPingRead, CapPingWrite,
	CapPublicRead,
	CapSettingsRead, CapSettingsWrite,
	CapTelegramRead, CapTelegramWrite,
	CapThemeRead, CapThemeWrite,
	CapTokensRead, CapTokensWrite,
	CapUsersRead, CapUsersWrite,
	CapWebhookWrite,
	CapWorkerRun,
}

// CapabilitiesForType returns the implicit capability set for legacy
// "type" values. Used at token-creation time when no explicit capability
// list is supplied; legacy rows in the DB are unaffected.
func CapabilitiesForType(tokenType string) []string {
	switch tokenType {
	case model.TokenTypeFull:
		return []string{CapAdmin, CapAgentConnect}
	case model.TokenTypeRestricted:
		return []string{CapPublicRead, CapKVRead}
	default:
		return []string{}
	}
}
