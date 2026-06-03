package model

import "time"

// WebhookSubscription is a third-party HTTP endpoint that wants to receive
// Yumi events. Signed with HMAC-SHA256 using the per-subscription secret.
type WebhookSubscription struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	URL           string     `json:"url"`
	Secret        string     `json:"-"`
	SecretPreview string     `json:"secret_preview,omitempty"`
	Events        []string   `json:"events"` // event types; "*" matches everything
	Enabled       bool       `json:"enabled"`
	LastStatus    int        `json:"last_status"`
	LastError     string     `json:"last_error"`
	LastSentAt    *time.Time `json:"last_sent_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// WebhookDelivery is one persisted attempt at sending a webhook.
type WebhookDelivery struct {
	ID             int64     `json:"id"`
	SubscriptionID int64     `json:"subscription_id"`
	EventID        string    `json:"event_id"`
	EventType      string    `json:"event_type"`
	StatusCode     int       `json:"status_code"`
	Error          string    `json:"error,omitempty"`
	Attempts       int       `json:"attempts"`
	CreatedAt      time.Time `json:"created_at"`
}

// Webhook event type constants (kept here because both publisher and
// subscription handlers reference them).
const (
	EventAgentOnline  = "agent.online"
	EventAgentOffline = "agent.offline"
	EventPingUp       = "ping.up"
	EventPingDown     = "ping.down"
)

// AllWebhookEventTypes is the catalogue surfaced by the dashboard.
var AllWebhookEventTypes = []string{
	EventAgentOnline,
	EventAgentOffline,
	EventPingUp,
	EventPingDown,
}
