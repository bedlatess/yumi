package model

import "time"

// WorkerJob is a stored JS script that runs on a recurring schedule. The
// schedule string is either "@every Ns|Nm|Nh" (lightweight) or a 5-field
// cron expression in server-local time.
type WorkerJob struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Schedule   string     `json:"schedule"`
	Script     string     `json:"script"`
	TokenID    int64      `json:"token_id,omitempty"` // owning token; runs in its KV namespace
	Enabled    bool       `json:"enabled"`
	Timeout    int        `json:"timeout"`     // override seconds; 0 = use site default
	LastRunAt  *time.Time `json:"last_run_at,omitempty"`
	NextRunAt  *time.Time `json:"next_run_at,omitempty"`
	LastStatus string     `json:"last_status"` // "ok" | "error" | ""
	LastError  string     `json:"last_error"`
	RunCount   int64      `json:"run_count"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// WorkerJobRun is one execution instance of a WorkerJob.
type WorkerJobRun struct {
	ID         int64     `json:"id"`
	JobID      int64     `json:"job_id"`
	StartedAt  time.Time `json:"started_at"`
	DurationMs int64     `json:"duration_ms"`
	Status     string    `json:"status"` // "ok" | "error" | "timeout"
	Error      string    `json:"error,omitempty"`
	ResultJSON string    `json:"result_json,omitempty"`
	Logs       string    `json:"logs,omitempty"`
}
