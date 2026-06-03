package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/yumi/server/model"
)

// migrateWebhooks creates the webhook tables. Called from migrate().
func (d *DB) migrateWebhooks() {
	d.conn.Exec(`CREATE TABLE IF NOT EXISTS webhook_subscriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		url TEXT NOT NULL,
		secret TEXT NOT NULL DEFAULT '',
		events TEXT NOT NULL DEFAULT '[]',
		enabled INTEGER NOT NULL DEFAULT 1,
		last_status INTEGER NOT NULL DEFAULT 0,
		last_error TEXT NOT NULL DEFAULT '',
		last_sent_at DATETIME NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	d.conn.Exec(`CREATE TABLE IF NOT EXISTS webhook_deliveries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		subscription_id INTEGER NOT NULL,
		event_id TEXT NOT NULL,
		event_type TEXT NOT NULL,
		status_code INTEGER NOT NULL DEFAULT 0,
		error TEXT NOT NULL DEFAULT '',
		attempts INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_sub ON webhook_deliveries(subscription_id, created_at DESC)`)
	d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_webhook_subs_enabled ON webhook_subscriptions(enabled)`)
}

func secretPreview(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 8 {
		return "••••"
	}
	return secret[:4] + "••••" + secret[len(secret)-4:]
}

func scanWebhookSubscription(scanner interface{ Scan(...interface{}) error }) (*model.WebhookSubscription, error) {
	w := &model.WebhookSubscription{}
	var enabled int
	var eventsJSON string
	var lastSentAt sql.NullTime
	if err := scanner.Scan(&w.ID, &w.Name, &w.URL, &w.Secret, &eventsJSON, &enabled, &w.LastStatus, &w.LastError, &lastSentAt, &w.CreatedAt, &w.UpdatedAt); err != nil {
		return nil, err
	}
	w.Enabled = enabled != 0
	if err := json.Unmarshal([]byte(eventsJSON), &w.Events); err != nil {
		w.Events = nil
	}
	if lastSentAt.Valid {
		w.LastSentAt = &lastSentAt.Time
	}
	w.SecretPreview = secretPreview(w.Secret)
	return w, nil
}

const webhookCols = `id, name, url, secret, events, enabled, last_status, last_error, last_sent_at, created_at, updated_at`

func (d *DB) ListWebhooks() ([]model.WebhookSubscription, error) {
	rows, err := d.conn.Query(`SELECT ` + webhookCols + ` FROM webhook_subscriptions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.WebhookSubscription{}
	for rows.Next() {
		w, err := scanWebhookSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *w)
	}
	return out, nil
}

func (d *DB) ListEnabledWebhooksForEvent(eventType string) ([]model.WebhookSubscription, error) {
	all, err := d.ListWebhooks()
	if err != nil {
		return nil, err
	}
	out := make([]model.WebhookSubscription, 0, len(all))
	for _, w := range all {
		if !w.Enabled {
			continue
		}
		if matchesEventFilter(w.Events, eventType) {
			out = append(out, w)
		}
	}
	return out, nil
}

func matchesEventFilter(filter []string, eventType string) bool {
	if len(filter) == 0 {
		return true
	}
	for _, e := range filter {
		e = strings.TrimSpace(e)
		if e == "*" || e == eventType {
			return true
		}
		if strings.HasSuffix(e, ".*") {
			prefix := strings.TrimSuffix(e, "*")
			if strings.HasPrefix(eventType, prefix) {
				return true
			}
		}
	}
	return false
}

func (d *DB) GetWebhook(id int64) (*model.WebhookSubscription, error) {
	return scanWebhookSubscription(d.conn.QueryRow(`SELECT `+webhookCols+` FROM webhook_subscriptions WHERE id = ?`, id))
}

func (d *DB) CreateWebhook(name, url, secret string, events []string, enabled bool) (*model.WebhookSubscription, error) {
	if events == nil {
		events = []string{}
	}
	eventsJSON, _ := json.Marshal(events)
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	r, err := d.conn.Exec(
		`INSERT INTO webhook_subscriptions (name, url, secret, events, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		name, url, secret, string(eventsJSON), enabledInt, time.Now(), time.Now())
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return d.GetWebhook(id)
}

func (d *DB) UpdateWebhook(id int64, name, url string, events []string, enabled bool) (*model.WebhookSubscription, error) {
	if events == nil {
		events = []string{}
	}
	eventsJSON, _ := json.Marshal(events)
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	_, err := d.conn.Exec(
		`UPDATE webhook_subscriptions SET name=?, url=?, events=?, enabled=?, updated_at=? WHERE id=?`,
		name, url, string(eventsJSON), enabledInt, time.Now(), id)
	if err != nil {
		return nil, err
	}
	return d.GetWebhook(id)
}

func (d *DB) DeleteWebhook(id int64) error {
	d.conn.Exec(`DELETE FROM webhook_deliveries WHERE subscription_id = ?`, id)
	_, err := d.conn.Exec(`DELETE FROM webhook_subscriptions WHERE id = ?`, id)
	return err
}

func (d *DB) RecordWebhookDelivery(subID int64, eventID, eventType string, statusCode int, errMsg string, attempts int) error {
	_, err := d.conn.Exec(
		`INSERT INTO webhook_deliveries (subscription_id, event_id, event_type, status_code, error, attempts, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		subID, eventID, eventType, statusCode, errMsg, attempts, time.Now())
	if err != nil {
		return err
	}
	_, err = d.conn.Exec(
		`UPDATE webhook_subscriptions SET last_status=?, last_error=?, last_sent_at=?, updated_at=? WHERE id=?`,
		statusCode, errMsg, time.Now(), time.Now(), subID)
	return err
}

func (d *DB) ListWebhookDeliveries(subID int64, limit int) ([]model.WebhookDelivery, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := d.conn.Query(
		`SELECT id, subscription_id, event_id, event_type, status_code, error, attempts, created_at FROM webhook_deliveries WHERE subscription_id=? ORDER BY id DESC LIMIT ?`,
		subID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.WebhookDelivery{}
	for rows.Next() {
		var v model.WebhookDelivery
		if err := rows.Scan(&v.ID, &v.SubscriptionID, &v.EventID, &v.EventType, &v.StatusCode, &v.Error, &v.Attempts, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (d *DB) CleanOldWebhookDeliveries(retentionHours int) error {
	_, err := d.conn.Exec(`DELETE FROM webhook_deliveries WHERE created_at < datetime('now', ?)`, fmt.Sprintf("-%d hours", retentionHours))
	return err
}
