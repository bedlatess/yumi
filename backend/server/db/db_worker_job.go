package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/yumi/server/model"
)

func (d *DB) migrateWorkerJobs() {
	d.conn.Exec(`CREATE TABLE IF NOT EXISTS worker_jobs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		schedule TEXT NOT NULL,
		script TEXT NOT NULL,
		token_id INTEGER NOT NULL DEFAULT 0,
		enabled INTEGER NOT NULL DEFAULT 1,
		timeout INTEGER NOT NULL DEFAULT 0,
		last_run_at DATETIME NULL,
		next_run_at DATETIME NULL,
		last_status TEXT NOT NULL DEFAULT '',
		last_error TEXT NOT NULL DEFAULT '',
		run_count INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_worker_jobs_enabled_next ON worker_jobs(enabled, next_run_at)`)
	d.conn.Exec(`CREATE TABLE IF NOT EXISTS worker_job_runs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		job_id INTEGER NOT NULL,
		started_at DATETIME NOT NULL,
		duration_ms INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT '',
		error TEXT NOT NULL DEFAULT '',
		result_json TEXT NOT NULL DEFAULT ''
	)`)
	d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_worker_job_runs_job ON worker_job_runs(job_id, started_at DESC)`)
	// Forward-compatible: add logs column if missing.
	d.conn.Exec(`ALTER TABLE worker_job_runs ADD COLUMN logs TEXT NOT NULL DEFAULT ''`)

	// HA lease table — used by the scheduler in multi-instance deployments
	// so the same job can never run concurrently. Single-instance mode
	// works without it (the table is just unused).
	d.conn.Exec(`CREATE TABLE IF NOT EXISTS worker_job_leases (
		job_id INTEGER PRIMARY KEY,
		holder TEXT NOT NULL,
		acquired_at DATETIME NOT NULL,
		expires_at DATETIME NOT NULL
	)`)
	d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_worker_job_leases_expires ON worker_job_leases(expires_at)`)
}

const workerJobCols = `id, name, schedule, script, token_id, enabled, timeout, last_run_at, next_run_at, last_status, last_error, run_count, created_at, updated_at`

func scanWorkerJob(scanner interface{ Scan(...interface{}) error }) (*model.WorkerJob, error) {
	j := &model.WorkerJob{}
	var enabled int
	var lastRunAt, nextRunAt sql.NullTime
	if err := scanner.Scan(&j.ID, &j.Name, &j.Schedule, &j.Script, &j.TokenID, &enabled, &j.Timeout, &lastRunAt, &nextRunAt, &j.LastStatus, &j.LastError, &j.RunCount, &j.CreatedAt, &j.UpdatedAt); err != nil {
		return nil, err
	}
	j.Enabled = enabled != 0
	if lastRunAt.Valid {
		j.LastRunAt = &lastRunAt.Time
	}
	if nextRunAt.Valid {
		j.NextRunAt = &nextRunAt.Time
	}
	return j, nil
}

func (d *DB) ListWorkerJobs() ([]model.WorkerJob, error) {
	rows, err := d.conn.Query(`SELECT ` + workerJobCols + ` FROM worker_jobs ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.WorkerJob{}
	for rows.Next() {
		j, err := scanWorkerJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *j)
	}
	return out, nil
}

// ListDueWorkerJobs returns enabled jobs whose next_run_at has passed.
func (d *DB) ListDueWorkerJobs(now time.Time) ([]model.WorkerJob, error) {
	rows, err := d.conn.Query(
		`SELECT `+workerJobCols+` FROM worker_jobs WHERE enabled=1 AND (next_run_at IS NULL OR next_run_at <= ?)`,
		now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.WorkerJob{}
	for rows.Next() {
		j, err := scanWorkerJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *j)
	}
	return out, nil
}

func (d *DB) GetWorkerJob(id int64) (*model.WorkerJob, error) {
	return scanWorkerJob(d.conn.QueryRow(`SELECT `+workerJobCols+` FROM worker_jobs WHERE id = ?`, id))
}

func (d *DB) CreateWorkerJob(name, schedule, script string, tokenID int64, enabled bool, timeoutSec int) (*model.WorkerJob, error) {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	r, err := d.conn.Exec(
		`INSERT INTO worker_jobs (name, schedule, script, token_id, enabled, timeout, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		name, schedule, script, tokenID, enabledInt, timeoutSec, time.Now(), time.Now())
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return d.GetWorkerJob(id)
}

func (d *DB) UpdateWorkerJob(id int64, name, schedule, script string, enabled bool, timeoutSec int) (*model.WorkerJob, error) {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	_, err := d.conn.Exec(
		`UPDATE worker_jobs SET name=?, schedule=?, script=?, enabled=?, timeout=?, updated_at=? WHERE id=?`,
		name, schedule, script, enabledInt, timeoutSec, time.Now(), id)
	if err != nil {
		return nil, err
	}
	return d.GetWorkerJob(id)
}

func (d *DB) SetWorkerJobEnabled(id int64, enabled bool) error {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	_, err := d.conn.Exec(`UPDATE worker_jobs SET enabled=?, updated_at=? WHERE id=?`, enabledInt, time.Now(), id)
	return err
}

func (d *DB) DeleteWorkerJob(id int64) error {
	d.conn.Exec(`DELETE FROM worker_job_runs WHERE job_id = ?`, id)
	_, err := d.conn.Exec(`DELETE FROM worker_jobs WHERE id = ?`, id)
	return err
}

// SetWorkerJobNextRun is used by the scheduler to pin the next firing.
func (d *DB) SetWorkerJobNextRun(id int64, next time.Time) error {
	_, err := d.conn.Exec(`UPDATE worker_jobs SET next_run_at=?, updated_at=? WHERE id=?`, next, time.Now(), id)
	return err
}

// MarkWorkerJobRan records the result of one run, advances counters, and
// schedules the next firing.
func (d *DB) MarkWorkerJobRan(id int64, ranAt time.Time, status, errMsg string, next time.Time) error {
	_, err := d.conn.Exec(
		`UPDATE worker_jobs SET last_run_at=?, next_run_at=?, last_status=?, last_error=?, run_count=run_count+1, updated_at=? WHERE id=?`,
		ranAt, next, status, errMsg, time.Now(), id)
	return err
}

func (d *DB) InsertWorkerJobRun(run *model.WorkerJobRun) error {
	_, err := d.conn.Exec(
		`INSERT INTO worker_job_runs (job_id, started_at, duration_ms, status, error, result_json, logs) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		run.JobID, run.StartedAt, run.DurationMs, run.Status, run.Error, run.ResultJSON, run.Logs)
	return err
}

func (d *DB) ListWorkerJobRuns(jobID int64, limit int) ([]model.WorkerJobRun, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := d.conn.Query(
		`SELECT id, job_id, started_at, duration_ms, status, error, result_json, COALESCE(logs,'') FROM worker_job_runs WHERE job_id=? ORDER BY id DESC LIMIT ?`,
		jobID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.WorkerJobRun{}
	for rows.Next() {
		var r model.WorkerJobRun
		if err := rows.Scan(&r.ID, &r.JobID, &r.StartedAt, &r.DurationMs, &r.Status, &r.Error, &r.ResultJSON, &r.Logs); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func (d *DB) CleanOldWorkerJobRuns(retentionHours int) error {
	_, err := d.conn.Exec(`DELETE FROM worker_job_runs WHERE started_at < datetime('now', ?)`, fmt.Sprintf("-%d hours", retentionHours))
	return err
}

// AcquireWorkerJobLease tries to take an exclusive lease on a job for the
// given holder. Returns true if acquired (caller may run the job), false
// otherwise. Existing leases are auto-released when expired so a crashed
// holder doesn't deadlock the schedule.
//
// Two-step transaction: clear stale leases, then INSERT OR IGNORE. With
// the worker_job_leases.job_id PRIMARY KEY this is race-free across
// SQLite connections — only one INSERT can succeed.
func (d *DB) AcquireWorkerJobLease(jobID int64, holder string, ttl time.Duration) (bool, error) {
	now := time.Now()
	// Reap any expired lease for this job first.
	if _, err := d.conn.Exec(`DELETE FROM worker_job_leases WHERE job_id=? AND expires_at <= ?`, jobID, now); err != nil {
		return false, err
	}
	res, err := d.conn.Exec(
		`INSERT OR IGNORE INTO worker_job_leases (job_id, holder, acquired_at, expires_at) VALUES (?, ?, ?, ?)`,
		jobID, holder, now, now.Add(ttl))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ReleaseWorkerJobLease drops the lease only if the supplied holder owns
// it. Idempotent on repeated calls / mismatched holder.
func (d *DB) ReleaseWorkerJobLease(jobID int64, holder string) error {
	_, err := d.conn.Exec(`DELETE FROM worker_job_leases WHERE job_id=? AND holder=?`, jobID, holder)
	return err
}

// GetTokenByID is needed by the scheduler so it can run a job in the
// owning token's namespace even though the token string isn't stored on
// the job row.
func (d *DB) GetTokenByID(id int64) (*model.Token, error) {
	rows, err := d.conn.Query(`SELECT id, name, token, type, capabilities, created_at, expires_at FROM tokens WHERE id=?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, fmt.Errorf("token not found")
	}
	t := &model.Token{}
	var expiresAt sql.NullTime
	var capabilitiesJSON string
	if err := rows.Scan(&t.ID, &t.Name, &t.Token, &t.Type, &capabilitiesJSON, &t.CreatedAt, &expiresAt); err != nil {
		return nil, err
	}
	if capabilitiesJSON != "" {
		if err := json.Unmarshal([]byte(capabilitiesJSON), &t.Capabilities); err != nil {
			t.Capabilities = nil
		}
	}
	if expiresAt.Valid {
		t.ExpiresAt = &expiresAt.Time
	}
	return t, nil
}
