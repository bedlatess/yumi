package model

import "time"

// Agent represents a monitored server/node (database model)
type Agent struct {
	ID        int64     `json:"id"`
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	Hostname  string    `json:"hostname"`
	IP        string    `json:"ip"`
	Country   string    `json:"country"`
	Region    string    `json:"region"`
	OS        string    `json:"os"`
	Arch      string    `json:"arch"`
	Version   string    `json:"version"`
	Status    string    `json:"status"`
	Tags      string    `json:"tags"`
	GroupName string    `json:"group_name"`
	Notes     string    `json:"notes"`
	LastSeen  time.Time `json:"last_seen"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Metric represents a single system metric snapshot from an agent
type Metric struct {
	ID            int64     `json:"id"`
	AgentID       int64     `json:"agent_id"`
	CPUPercent    float64   `json:"cpu_percent"`
	MemoryTotal   uint64    `json:"memory_total"`
	MemoryUsed    uint64    `json:"memory_used"`
	MemoryPercent float64   `json:"memory_percent"`
	DiskTotal     uint64    `json:"disk_total"`
	DiskUsed      uint64    `json:"disk_used"`
	DiskPercent   float64   `json:"disk_percent"`
	NetworkRx     uint64    `json:"network_rx"`
	NetworkTx     uint64    `json:"network_tx"`
	Uptime        uint64    `json:"uptime"`
	Load1         float64   `json:"load_1"`
	Load5         float64   `json:"load_5"`
	Load15        float64   `json:"load_15"`
	Timestamp     time.Time `json:"timestamp"`
}

// User represents an admin dashboard user
type User struct {
	ID            int64     `json:"id"`
	Username      string    `json:"username"`
	PasswordHash  string    `json:"-"`
	IsAdmin       bool      `json:"is_admin"`
	OAuthProvider string    `json:"oauth_provider,omitempty"`
	OAuthID       string    `json:"oauth_id,omitempty"`
	Email         string    `json:"email,omitempty"`
	AvatarURL     string    `json:"avatar_url,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// Token type constants
const (
	TokenTypeFull       = "full"
	TokenTypeRestricted = "restricted"
)

// Token represents an API token
type Token struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Token        string     `json:"token"`
	Type         string     `json:"type"`
	Capabilities []string   `json:"capabilities"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (t *Token) HasCapability(cap string) bool {
	if cap == "" {
		return true
	}
	// Implicit fallback for legacy rows whose capabilities array is empty.
	caps := t.Capabilities
	if len(caps) == 0 {
		switch t.Type {
		case TokenTypeFull:
			caps = []string{"admin", "agent:connect"}
		case TokenTypeRestricted:
			caps = []string{"public:read", "kv:read"}
		}
	}
	// Derive the namespace prefix once (e.g. "ping:read" -> "ping").
	ns := ""
	for i := 0; i < len(cap); i++ {
		if cap[i] == ':' {
			ns = cap[:i]
			break
		}
	}
	for _, c := range caps {
		if c == "admin" || c == cap {
			return true
		}
		if ns != "" && len(c) == len(ns)+2 && c[:len(ns)] == ns && c[len(ns):] == ":*" {
			return true
		}
	}
	return false
}

// SiteSettings represents key-value site configuration
type SiteSettings struct {
	ID    int64  `json:"id"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

// OAuthAdmin represents an oauth-admin whitelist entry (DB uses "identifier" column, not email)
type OAuthAdmin struct {
	ID         int64     `json:"id"`
	Provider   string    `json:"provider"`
	Identifier string    `json:"identifier"`
	AddedBy    int64     `json:"added_by,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// PingTarget represents a ping check endpoint with multiple sources
type PingTarget struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Host        string       `json:"host"`
	Port        int          `json:"port"`
	Type        string       `json:"type"`
	Interval    int          `json:"interval"`
	Timeout     int          `json:"timeout"`
	Status      string       `json:"status"`
	LastLatency float64      `json:"last_latency"`
	LastChecked *time.Time   `json:"last_checked"`
	Sources     []PingSource `json:"sources,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// PingSource represents a ping source location/network
type PingSource struct {
	ID        int64      `json:"id"`
	TargetID  int64      `json:"target_id"`
	Name      string     `json:"name"`
	Region    string     `json:"region"`
	Status    string     `json:"status"`
	Latency   float64    `json:"latency"`
	LastCheck *time.Time `json:"last_check"`
}

// PingResult represents a single ping check result from a source
type PingResult struct {
	ID         int64     `json:"id"`
	TargetID   int64     `json:"target_id"`
	AgentID    int64     `json:"agent_id"`
	SourceID   int64     `json:"source_id"`
	SourceName string    `json:"source_name"`
	Success    bool      `json:"success"`
	Latency    float64   `json:"latency"`
	Error      string    `json:"error"`
	Timestamp  time.Time `json:"timestamp"`
}

// PingTargetBroadcast is sent over WS to agents for distributed probing
type PingTargetBroadcast struct {
	Targets []PingTargetBrief `json:"targets"`
}

type PingTargetBrief struct {
	ID       int64  `json:"id"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Type     string `json:"type"`
	Interval int    `json:"interval"`
	Timeout  int    `json:"timeout"`
}

// PingResultReport is sent from agent to server with local ping results
type PingResultReport struct {
	NodeID  int64             `json:"node_id,omitempty"`
	AgentID int64             `json:"agent_id,omitempty"`
	Results []PingResultBrief `json:"results"`
}

type PingResultBrief struct {
	NodeID   int64   `json:"node_id,omitempty"`
	AgentID  int64   `json:"agent_id,omitempty"`
	TargetID int64   `json:"target_id"`
	Success  bool    `json:"success"`
	Latency  float64 `json:"latency"`
	Error    string  `json:"error,omitempty"`
}

type NodePingTargetStatus struct {
	TargetID  int64   `json:"target_id"`
	Name      string  `json:"name"`
	Success   bool    `json:"success"`
	Latency   float64 `json:"latency"`
	Error     string  `json:"error,omitempty"`
	Timestamp string  `json:"timestamp,omitempty"`
}

// PingChartPoint represents a single time-series point for ping chart
type PingChartPoint struct {
	Timestamp string             `json:"timestamp"`
	Values    map[string]float64 `json:"values"`
}

// TelegramBot represents a Telegram bot binding managed from the dashboard.
type TelegramBot struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	BotUsername    string     `json:"bot_username"`
	OwnerUsername  string     `json:"owner_username"`
	ChatID         string     `json:"chat_id,omitempty"`
	APIToken       string     `json:"-"`
	TokenPreview   string     `json:"token_preview,omitempty"`
	Enabled        bool       `json:"enabled"`
	AlertEnabled   bool       `json:"alert_enabled"`
	AlertCPU       float64    `json:"alert_cpu"`
	AlertMemory    float64    `json:"alert_memory"`
	AlertDisk      float64    `json:"alert_disk"`
	OfflineMinutes int        `json:"offline_minutes"`
	NotifyRecovery bool       `json:"notify_recovery"`
	LastTestAt     *time.Time `json:"last_test_at,omitempty"`
	LastError      string     `json:"last_error,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// TelegramBotCommand is a Telegram Bot API command managed from the tgbot console.
type TelegramBotCommand struct {
	ID          int64     `json:"id"`
	BotID       int64     `json:"bot_id"`
	Command     string    `json:"command"`
	Description string    `json:"description"`
	Response    string    `json:"response"`
	Enabled     bool      `json:"enabled"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TelegramMonitorOverview summarizes monitored nodes for bot/public API clients.
type TelegramMonitorOverview struct {
	GeneratedAt     time.Time `json:"generated_at"`
	TotalAgents     int       `json:"total_agents"`
	OnlineAgents    int       `json:"online_agents"`
	OfflineAgents   int       `json:"offline_agents"`
	AlertCount      int       `json:"alert_count"`
	AverageCPU      float64   `json:"average_cpu"`
	AverageMemory   float64   `json:"average_memory"`
	AverageDisk     float64   `json:"average_disk"`
	MemoryTotal     uint64    `json:"memory_total"`
	MemoryUsed      uint64    `json:"memory_used"`
	DiskTotal       uint64    `json:"disk_total"`
	DiskUsed        uint64    `json:"disk_used"`
	NetworkRx       uint64    `json:"network_rx"`
	NetworkTx       uint64    `json:"network_tx"`
	CPUThreshold    float64   `json:"cpu_threshold"`
	MemoryThreshold float64   `json:"memory_threshold"`
	DiskThreshold   float64   `json:"disk_threshold"`
	OfflineMinutes  int       `json:"offline_minutes"`
}

// TelegramMonitorNode is a bot-friendly node snapshot including sizes and alerts.
type TelegramMonitorNode struct {
	ID            int64           `json:"id"`
	Name          string          `json:"name"`
	Hostname      string          `json:"hostname"`
	Status        string          `json:"status"`
	GroupName     string          `json:"group_name"`
	Tags          string          `json:"tags"`
	CPUPercent    float64         `json:"cpu_percent"`
	MemoryTotal   uint64          `json:"memory_total"`
	MemoryUsed    uint64          `json:"memory_used"`
	MemoryPercent float64         `json:"memory_percent"`
	DiskTotal     uint64          `json:"disk_total"`
	DiskUsed      uint64          `json:"disk_used"`
	DiskPercent   float64         `json:"disk_percent"`
	NetworkRx     uint64          `json:"network_rx"`
	NetworkTx     uint64          `json:"network_tx"`
	Uptime        uint64          `json:"uptime"`
	Load1         float64         `json:"load_1"`
	Load5         float64         `json:"load_5"`
	Load15        float64         `json:"load_15"`
	LastSeen      string          `json:"last_seen"`
	Alerts        []TelegramAlert `json:"alerts"`
}

// TelegramAlert describes a bot-ready warning generated from the latest metrics.
type TelegramAlert struct {
	Level     string    `json:"level"`
	Kind      string    `json:"kind"`
	AgentID   int64     `json:"agent_id"`
	AgentName string    `json:"agent_name"`
	Message   string    `json:"message"`
	Value     float64   `json:"value"`
	Threshold float64   `json:"threshold"`
	CreatedAt time.Time `json:"created_at"`
}

// PublicStatus wraps the public-facing status response
type PublicStatus struct {
	Agents []PublicAgent `json:"agents"`
}

// PublicAgent is agent info safe for public viewing
type PublicAgent struct {
	ID            int64   `json:"id"`
	UUID          string  `json:"uuid"`
	Name          string  `json:"name"`
	Hostname      string  `json:"hostname"`
	Status        string  `json:"status"`
	OS            string  `json:"os"`
	Arch          string  `json:"arch"`
	Country       string  `json:"country"`
	Region        string  `json:"region"`
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryPercent float64 `json:"memory_percent"`
	MemoryTotal   uint64  `json:"memory_total"`
	MemoryUsed    uint64  `json:"memory_used"`
	DiskPercent   float64 `json:"disk_percent"`
	DiskTotal     uint64  `json:"disk_total"`
	DiskUsed      uint64  `json:"disk_used"`
	NetworkRx     uint64  `json:"network_rx"`
	NetworkTx     uint64  `json:"network_tx"`
	LatestRTT     float64 `json:"latest_rtt,omitempty"`
	LatestPingID  int64   `json:"latest_ping_id,omitempty"`
	Load1         float64 `json:"load_1"`
	Load5         float64 `json:"load_5"`
	Load15        float64 `json:"load_15"`
	Uptime        uint64  `json:"uptime"`
	LastSeen      string  `json:"last_seen"`
	Tags          string  `json:"tags"`
	GroupName     string  `json:"group_name"`
}

// WSMessage is the websocket message envelope
type WSMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload,omitempty"`
}

// AgentInfo sent with agent_hello
type AgentInfo struct {
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Version  string `json:"version"`
	Country  string `json:"country"`
	Region   string `json:"region"`
}

// MetricPayload sent with metrics_push
type MetricPayload struct {
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryTotal   uint64  `json:"memory_total"`
	MemoryUsed    uint64  `json:"memory_used"`
	MemoryPercent float64 `json:"memory_percent"`
	DiskTotal     uint64  `json:"disk_total"`
	DiskUsed      uint64  `json:"disk_used"`
	DiskPercent   float64 `json:"disk_percent"`
	NetworkRx     uint64  `json:"network_rx"`
	NetworkTx     uint64  `json:"network_tx"`
	Uptime        uint64  `json:"uptime"`
	Load1         float64 `json:"load_1"`
	Load5         float64 `json:"load_5"`
	Load15        float64 `json:"load_15"`
}

// WebSocket message type constants
const (
	WSTypeAgentHello   = "agent_hello"
	WSTypeMetricsPush  = "metrics_push"
	WSTypeStatusUpdate = "status_update"
	WSTypePing         = "ping"
	WSTypePong         = "pong"
	WSTypeAuthOK       = "auth_ok"
	WSTypeMetricsAck   = "metrics_ack"
	WSTypePingTargets  = "ping_targets"
	WSTypePingResult   = "ping_result"
)
