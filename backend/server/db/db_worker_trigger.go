package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/yumi/server/model"
)

func (d *DB) migrateWorkerTriggers() {
	d.conn.Exec(`CREATE TABLE IF NOT EXISTS worker_triggers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		slug TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		script TEXT NOT NULL,
		token_id INTEGER NOT NULL DEFAULT 0,
		enabled INTEGER NOT NULL DEFAULT 1,
		methods TEXT NOT NULL DEFAULT 'POST',
		secret TEXT NOT NULL DEFAULT '',
		timeout INTEGER NOT NULL DEFAULT 0,
		call_count INTEGER NOT NULL DEFAULT 0,
		last_call_at DATETIME NULL,
		last_status TEXT NOT NULL DEFAULT '',
		last_error TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_worker_triggers_slug ON worker_triggers(slug)`)
	d.conn.Exec(`CREATE TABLE IF NOT EXISTS worker_trigger_calls (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		trigger_id INTEGER NOT NULL,
		started_at DATETIME NOT NULL,
		duration_ms INTEGER NOT NULL DEFAULT 0,
		method TEXT NOT NULL DEFAULT '',
		status_code INTEGER NOT NULL DEFAULT 0,
		remote_ip TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT '',
		error TEXT NOT NULL DEFAULT ''
	)`)
	d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_worker_trigger_calls_trig ON worker_trigger_calls(trigger_id, started_at DESC)`)
	d.conn.Exec(`ALTER TABLE worker_trigger_calls ADD COLUMN logs TEXT NOT NULL DEFAULT ''`)
}

const workerTriggerCols = `id, slug, name, script, token_id, enabled, methods, secret, timeout, call_count, last_call_at, last_status, last_error, created_at, updated_at`

func scanWorkerTrigger(scanner interface{ Scan(...interface{}) error }) (*model.WorkerTrigger, error) {
	t := &model.WorkerTrigger{}
	var enabled int
	var lastCallAt sql.NullTime
	if err := scanner.Scan(&t.ID, &t.Slug, &t.Name, &t.Script, &t.TokenID, &enabled, &t.Methods, &t.Secret, &t.Timeout, &t.CallCount, &lastCallAt, &t.LastStatus, &t.LastError, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return nil, err
	}
	t.Enabled = enabled != 0
	t.HasSecret = t.Secret != ""
	if lastCallAt.Valid {
		t.LastCallAt = &lastCallAt.Time
	}
	return t, nil
}

func (d *DB) ListWorkerTriggers() ([]model.WorkerTrigger, error) {
	rows, err := d.conn.Query(`SELECT ` + workerTriggerCols + ` FROM worker_triggers ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.WorkerTrigger{}
	for rows.Next() {
		t, err := scanWorkerTrigger(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, nil
}

func (d *DB) GetWorkerTrigger(id int64) (*model.WorkerTrigger, error) {
	return scanWorkerTrigger(d.conn.QueryRow(`SELECT `+workerTriggerCols+` FROM worker_triggers WHERE id=?`, id))
}

func (d *DB) GetWorkerTriggerBySlug(slug string) (*model.WorkerTrigger, error) {
	return scanWorkerTrigger(d.conn.QueryRow(`SELECT `+workerTriggerCols+` FROM worker_triggers WHERE slug=?`, slug))
}

func (d *DB) CreateWorkerTrigger(slug, name, script string, tokenID int64, enabled bool, methods, secret string, timeoutSec int) (*model.WorkerTrigger, error) {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	r, err := d.conn.Exec(
		`INSERT INTO worker_triggers (slug, name, script, token_id, enabled, methods, secret, timeout, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		slug, name, script, tokenID, enabledInt, methods, secret, timeoutSec, time.Now(), time.Now())
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return d.GetWorkerTrigger(id)
}

func (d *DB) UpdateWorkerTrigger(id int64, name, script string, enabled bool, methods string, timeoutSec int) (*model.WorkerTrigger, error) {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	_, err := d.conn.Exec(
		`UPDATE worker_triggers SET name=?, script=?, enabled=?, methods=?, timeout=?, updated_at=? WHERE id=?`,
		name, script, enabledInt, methods, timeoutSec, time.Now(), id)
	if err != nil {
		return nil, err
	}
	return d.GetWorkerTrigger(id)
}

// RotateWorkerTriggerSecret stores a new HMAC secret and returns the
// updated record. Pass "" to clear and disable signing.
func (d *DB) RotateWorkerTriggerSecret(id int64, secret string) (*model.WorkerTrigger, error) {
	_, err := d.conn.Exec(`UPDATE worker_triggers SET secret=?, updated_at=? WHERE id=?`, secret, time.Now(), id)
	if err != nil {
		return nil, err
	}
	return d.GetWorkerTrigger(id)
}

func (d *DB) DeleteWorkerTrigger(id int64) error {
	d.conn.Exec(`DELETE FROM worker_trigger_calls WHERE trigger_id=?`, id)
	_, err := d.conn.Exec(`DELETE FROM worker_triggers WHERE id=?`, id)
	return err
}

func (d *DB) MarkWorkerTriggerCall(id int64, status, errMsg string) error {
	_, err := d.conn.Exec(
		`UPDATE worker_triggers SET call_count=call_count+1, last_call_at=?, last_status=?, last_error=?, updated_at=? WHERE id=?`,
		time.Now(), status, errMsg, time.Now(), id)
	return err
}

func (d *DB) InsertWorkerTriggerCall(call *model.WorkerTriggerCall) error {
	_, err := d.conn.Exec(
		`INSERT INTO worker_trigger_calls (trigger_id, started_at, duration_ms, method, status_code, remote_ip, status, error, logs) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		call.TriggerID, call.StartedAt, call.DurationMs, call.Method, call.StatusCode, call.RemoteIP, call.Status, call.Error, call.Logs)
	return err
}

func (d *DB) ListWorkerTriggerCalls(triggerID int64, limit int) ([]model.WorkerTriggerCall, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := d.conn.Query(
		`SELECT id, trigger_id, started_at, duration_ms, method, status_code, remote_ip, status, error, COALESCE(logs,'') FROM worker_trigger_calls WHERE trigger_id=? ORDER BY id DESC LIMIT ?`,
		triggerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.WorkerTriggerCall{}
	for rows.Next() {
		var c model.WorkerTriggerCall
		if err := rows.Scan(&c.ID, &c.TriggerID, &c.StartedAt, &c.DurationMs, &c.Method, &c.StatusCode, &c.RemoteIP, &c.Status, &c.Error, &c.Logs); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func (d *DB) CleanOldWorkerTriggerCalls(retentionHours int) error {
	_, err := d.conn.Exec(`DELETE FROM worker_trigger_calls WHERE started_at < datetime('now', ?)`, fmt.Sprintf("-%d hours", retentionHours))
	return err
}
