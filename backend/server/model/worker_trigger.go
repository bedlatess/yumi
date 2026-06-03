package model

import "time"

// WorkerTrigger is an HTTP webhook-in: a public URL that runs a stored JS
// script when called. The script receives the request payload through a
// `request` global and returns a JSON-serializable response value that
// Yumi sends back as the HTTP response body.
type WorkerTrigger struct {
	ID         int64     `json:"id"`
	Slug       string    `json:"slug"`        // public URL component, [a-z0-9-_]
	Name       string    `json:"name"`
	Script     string    `json:"script"`
	TokenID    int64     `json:"token_id,omitempty"`
	Enabled    bool      `json:"enabled"`
	Methods    string    `json:"methods"`     // comma-separated, e.g. "GET,POST"
	Secret     string    `json:"-"`           // optional HMAC; verify X-Yumi-Signature
	HasSecret  bool      `json:"has_secret"`
	Timeout    int       `json:"timeout"`     // override seconds; 0 = site default
	CallCount  int64     `json:"call_count"`
	LastCallAt *time.Time `json:"last_call_at,omitempty"`
	LastStatus string    `json:"last_status"`
	LastError  string    `json:"last_error"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// WorkerTriggerCall is one invocation of a trigger, persisted for audit.
type WorkerTriggerCall struct {
	ID         int64     `json:"id"`
	TriggerID  int64     `json:"trigger_id"`
	StartedAt  time.Time `json:"started_at"`
	DurationMs int64     `json:"duration_ms"`
	Method     string    `json:"method"`
	StatusCode int       `json:"status_code"`
	RemoteIP   string    `json:"remote_ip"`
	Status     string    `json:"status"` // ok | error | timeout | denied
	Error      string    `json:"error,omitempty"`
	Logs       string    `json:"logs,omitempty"`
}
