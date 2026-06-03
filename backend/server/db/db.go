package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/yumi/server/model"
	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path+"?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(5)

	d := &DB{conn: conn}
	if err := d.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return d, nil
}

func (d *DB) Close() error { return d.conn.Close() }

func (d *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS agents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		uuid TEXT DEFAULT '',
		name TEXT NOT NULL,
		hostname TEXT NOT NULL,
		ip TEXT DEFAULT '',
		country TEXT DEFAULT '',
		region TEXT DEFAULT '',
		os TEXT DEFAULT '',
		arch TEXT DEFAULT '',
		version TEXT DEFAULT '',
		status TEXT DEFAULT 'offline',
		tags TEXT DEFAULT '',
		group_name TEXT DEFAULT '',
		notes TEXT DEFAULT '',
		last_seen DATETIME DEFAULT CURRENT_TIMESTAMP,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS metrics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		agent_id INTEGER NOT NULL,
		cpu_percent REAL DEFAULT 0,
		memory_total INTEGER DEFAULT 0,
		memory_used INTEGER DEFAULT 0,
		memory_percent REAL DEFAULT 0,
		disk_total INTEGER DEFAULT 0,
		disk_used INTEGER DEFAULT 0,
		disk_percent REAL DEFAULT 0,
		network_rx INTEGER DEFAULT 0,
		network_tx INTEGER DEFAULT 0,
		uptime INTEGER DEFAULT 0,
		load_1 REAL DEFAULT 0,
		load_5 REAL DEFAULT 0,
		load_15 REAL DEFAULT 0,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS tokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		token TEXT UNIQUE NOT NULL,
		type TEXT NOT NULL DEFAULT 'full',
			capabilities TEXT DEFAULT '[]',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		expires_at DATETIME NULL
	);
	CREATE TABLE IF NOT EXISTS yumi_kv (
			key TEXT PRIMARY KEY,
			value TEXT,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS ping_targets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		host TEXT NOT NULL,
		port INTEGER DEFAULT 80,
		type TEXT NOT NULL DEFAULT 'tcp',
		interval INTEGER DEFAULT 60,
		timeout INTEGER DEFAULT 5,
		status TEXT DEFAULT 'unknown',
		last_latency REAL DEFAULT 0,
		last_checked DATETIME NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS ping_sources (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		target_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		region TEXT DEFAULT '',
		status TEXT DEFAULT 'unknown',
		latency REAL DEFAULT 0,
		last_check DATETIME NULL,
		FOREIGN KEY (target_id) REFERENCES ping_targets(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS ping_results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		target_id INTEGER NOT NULL,
		agent_id INTEGER DEFAULT 0,
		source_id INTEGER DEFAULT 0,
		source_name TEXT DEFAULT '',
		success INTEGER NOT NULL DEFAULT 0,
		latency REAL DEFAULT 0,
		error TEXT DEFAULT '',
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (target_id) REFERENCES ping_targets(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_metrics_agent_id ON metrics(agent_id);
	CREATE INDEX IF NOT EXISTS idx_metrics_agent_ts ON metrics(agent_id, timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_metrics_timestamp ON metrics(timestamp);
	CREATE INDEX IF NOT EXISTS idx_agents_status ON agents(status);
	CREATE INDEX IF NOT EXISTS idx_agents_hostname ON agents(hostname);
	CREATE INDEX IF NOT EXISTS idx_agents_group_name ON agents(group_name);
	CREATE INDEX IF NOT EXISTS idx_ping_results_target ON ping_results(target_id);
	CREATE INDEX IF NOT EXISTS idx_ping_results_ts ON ping_results(timestamp);
	CREATE INDEX IF NOT EXISTS idx_ping_results_target_ts ON ping_results(target_id, timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_ping_results_target_agent_ts ON ping_results(target_id, agent_id, timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_ping_results_agent_success_ts ON ping_results(agent_id, success, timestamp DESC);

	CREATE INDEX IF NOT EXISTS idx_ping_sources_target ON ping_sources(target_id);
	CREATE TABLE IF NOT EXISTS site_settings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT UNIQUE NOT NULL,
		value TEXT NOT NULL DEFAULT '',
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
		CREATE TABLE IF NOT EXISTS oauth_admins (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			provider TEXT NOT NULL,
			identifier TEXT NOT NULL,
			added_by INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(provider, identifier)
		);
		CREATE TABLE IF NOT EXISTS telegram_bots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			bot_username TEXT NOT NULL DEFAULT '',
			owner_username TEXT NOT NULL DEFAULT '',
			chat_id TEXT DEFAULT '',
			api_token TEXT NOT NULL,
			enabled INTEGER DEFAULT 1,
			alert_enabled INTEGER DEFAULT 1,
			alert_cpu REAL DEFAULT 85,
			alert_memory REAL DEFAULT 85,
			alert_disk REAL DEFAULT 90,
			offline_minutes INTEGER DEFAULT 5,
			notify_recovery INTEGER DEFAULT 1,
			last_test_at DATETIME NULL,
			last_error TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS telegram_bot_commands (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bot_id INTEGER NOT NULL,
			command TEXT NOT NULL,
			description TEXT NOT NULL,
			response TEXT DEFAULT '',
			enabled INTEGER DEFAULT 1,
			sort_order INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (bot_id) REFERENCES telegram_bots(id) ON DELETE CASCADE,
			UNIQUE(bot_id, command)
		);
		CREATE INDEX IF NOT EXISTS idx_telegram_bots_enabled ON telegram_bots(enabled);
		CREATE INDEX IF NOT EXISTS idx_telegram_bots_owner ON telegram_bots(owner_username);
		CREATE INDEX IF NOT EXISTS idx_telegram_bot_commands_bot ON telegram_bot_commands(bot_id);
		CREATE INDEX IF NOT EXISTS idx_telegram_bot_commands_enabled ON telegram_bot_commands(bot_id, enabled);
	`
	_, err := d.conn.Exec(schema)

	// Migrate: add agent_id column to ping_results if missing (SQLite: ignore error if already exists)
	d.conn.Exec(`ALTER TABLE ping_results ADD COLUMN agent_id INTEGER DEFAULT 0`)
	d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_ping_results_agent ON ping_results(agent_id)`)

	// Seed default site settings
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('page_title', 'System Status')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('page_subtitle', '')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('favicon_url', '')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('custom_css', '')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('custom_html_head', '')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('custom_html_footer', '')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('footer_text', 'Powered by Yumi')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('brand_name', 'Yumi')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('show_stats_bar', 'true')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('show_filter_bar', 'true')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('show_footer', 'true')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('show_groups', 'true')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('announcement_text', '')")
	d.conn.Exec("INSERT OR IGNORE INTO site_settings (key, value) VALUES ('announcement_enabled', 'false')")

	// Add new columns for existing databases (ignore errors if already present)
	if err == nil {
		d.conn.Exec("ALTER TABLE agents ADD COLUMN uuid TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE agents ADD COLUMN country TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE agents ADD COLUMN region TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE agents ADD COLUMN tags TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE agents ADD COLUMN group_name TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE agents ADD COLUMN notes TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE ping_results ADD COLUMN source_id INTEGER DEFAULT 0")
		d.conn.Exec("ALTER TABLE ping_results ADD COLUMN source_name TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE users ADD COLUMN oauth_provider TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE users ADD COLUMN oauth_id TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE users ADD COLUMN email TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE users ADD COLUMN avatar_url TEXT DEFAULT ''")
		d.conn.Exec("ALTER TABLE tokens ADD COLUMN capabilities TEXT DEFAULT '[]'")
		d.conn.Exec(`CREATE TABLE IF NOT EXISTS telegram_bot_commands (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bot_id INTEGER NOT NULL,
			command TEXT NOT NULL,
			description TEXT NOT NULL,
			response TEXT DEFAULT '',
			enabled INTEGER DEFAULT 1,
			sort_order INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (bot_id) REFERENCES telegram_bots(id) ON DELETE CASCADE,
			UNIQUE(bot_id, command)
		)`)
		d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_telegram_bot_commands_bot ON telegram_bot_commands(bot_id)`)
		d.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_telegram_bot_commands_enabled ON telegram_bot_commands(bot_id, enabled)`)
	}

	d.migrateWebhooks()
	d.migrateWorkerJobs()
	d.migrateWorkerTriggers()

	return err
}

// --- Users ---
func (d *DB) CreateUser(username, passwordHash string) (*model.User, error) {
	r, err := d.conn.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", username, passwordHash)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return &model.User{ID: id, Username: username, CreatedAt: time.Now()}, nil
}

func (d *DB) GetUserByUsername(username string) (*model.User, error) {
	u := &model.User{}
	err := d.conn.QueryRow("SELECT id, username, password_hash, oauth_provider, oauth_id, email, avatar_url, created_at FROM users WHERE username = ?", username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.OAuthProvider, &u.OAuthID, &u.Email, &u.AvatarURL, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (d *DB) GetUserByID(id int64) (*model.User, error) {
	u := &model.User{}
	err := d.conn.QueryRow("SELECT id, username, password_hash, oauth_provider, oauth_id, email, avatar_url, created_at FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.OAuthProvider, &u.OAuthID, &u.Email, &u.AvatarURL, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (d *DB) ListUsers() ([]model.User, error) {
	rows, err := d.conn.Query("SELECT id, username, password_hash, oauth_provider, oauth_id, email, avatar_url, created_at FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.OAuthProvider, &u.OAuthID, &u.Email, &u.AvatarURL, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (d *DB) CountUsers() (int, error) {
	var count int
	if err := d.conn.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (d *DB) UpdateUserPassword(userID int64, passwordHash string) error {
	_, err := d.conn.Exec("UPDATE users SET password_hash=? WHERE id=?", passwordHash, userID)
	return err
}

func (d *DB) DeleteUser(id int64) error {
	_, err := d.conn.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// --- Agents ---
var agentCols = `id, uuid, name, hostname, ip, country, region, os, arch, version, status, tags, group_name, notes, last_seen, created_at, updated_at`

func scanAgent(scanner interface{ Scan(...interface{}) error }) (*model.Agent, error) {
	a := &model.Agent{}
	err := scanner.Scan(&a.ID, &a.UUID, &a.Name, &a.Hostname, &a.IP, &a.Country, &a.Region, &a.OS, &a.Arch, &a.Version, &a.Status, &a.Tags, &a.GroupName, &a.Notes, &a.LastSeen, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func scanAgentRow(rows *sql.Rows) (*model.Agent, error) {
	a := &model.Agent{}
	err := rows.Scan(&a.ID, &a.UUID, &a.Name, &a.Hostname, &a.IP, &a.Country, &a.Region, &a.OS, &a.Arch, &a.Version, &a.Status, &a.Tags, &a.GroupName, &a.Notes, &a.LastSeen, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func (d *DB) UpsertAgent(info *model.AgentInfo, ip string) (*model.Agent, error) {
	existing, err := d.GetAgentByHostname(info.Hostname)
	if err == nil {
		// Never overwrite user-customized name — keep whatever is in DB
		name := existing.Name
		if name == "" {
			name = info.Name
			if name == "" {
				name = info.Hostname
			}
		}
		o := info.OS
		if o == "" {
			o = existing.OS
		}
		arch := info.Arch
		if arch == "" {
			arch = existing.Arch
		}
		version := info.Version
		if version == "" {
			version = existing.Version
		}
		uuid := info.UUID
		if uuid == "" {
			uuid = existing.UUID
		}
		country := info.Country
		if country == "" {
			country = existing.Country
		}
		region := info.Region
		if region == "" {
			region = existing.Region
		}
		agentIP := ip
		if agentIP == "" {
			agentIP = existing.IP
		}
		_, err = d.conn.Exec(`UPDATE agents SET name=?, uuid=?, ip=?, country=?, region=?, os=?, arch=?, version=?, status='online', last_seen=?, updated_at=? WHERE id=?`,
			name, uuid, agentIP, country, region, o, arch, version, time.Now(), time.Now(), existing.ID)
		if err != nil {
			return nil, err
		}
		existing.Name = name
		existing.UUID = uuid
		existing.IP = agentIP
		existing.Country = country
		existing.Region = region
		existing.OS = o
		existing.Arch = arch
		existing.Version = version
		existing.Status = "online"
		existing.LastSeen = time.Now()
		return existing, nil
	}
	r, err := d.conn.Exec(`INSERT INTO agents (name, hostname, uuid, ip, country, region, os, arch, version, status, last_seen) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'online', ?)`,
		info.Name, info.Hostname, info.UUID, ip, info.Country, info.Region, info.OS, info.Arch, info.Version, time.Now())
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return &model.Agent{
		ID: id, UUID: info.UUID, Name: info.Name, Hostname: info.Hostname, IP: ip,
		Country: info.Country, Region: info.Region, OS: info.OS, Arch: info.Arch,
		Version: info.Version, Status: "online", LastSeen: time.Now(), CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}, nil
}

func (d *DB) TouchAgent(id int64) error {
	_, err := d.conn.Exec("UPDATE agents SET last_seen=?, updated_at=?, status='online' WHERE id=?", time.Now(), time.Now(), id)
	return err
}

func (d *DB) UpdateAgent(id int64, name, tags, groupName, notes, country, region string) (*model.Agent, error) {
	_, err := d.conn.Exec(`UPDATE agents SET name=?, tags=?, group_name=?, notes=?, country=?, region=?, updated_at=? WHERE id=?`,
		name, tags, groupName, notes, country, region, time.Now(), id)
	if err != nil {
		return nil, err
	}
	return d.GetAgentByID(id)
}

func (d *DB) DeleteAgent(id int64) error {
	d.conn.Exec("DELETE FROM metrics WHERE agent_id = ?", id)
	_, err := d.conn.Exec("DELETE FROM agents WHERE id = ?", id)
	return err
}

func (d *DB) GetAgentByHostname(hostname string) (*model.Agent, error) {
	return scanAgent(d.conn.QueryRow(`SELECT `+agentCols+` FROM agents WHERE hostname = ?`, hostname))
}

func (d *DB) GetAgentByID(id int64) (*model.Agent, error) {
	return scanAgent(d.conn.QueryRow(`SELECT `+agentCols+` FROM agents WHERE id = ?`, id))
}

func (d *DB) ListAgents() ([]model.Agent, error) {
	rows, err := d.conn.Query(`SELECT ` + agentCols + ` FROM agents ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var agents []model.Agent
	for rows.Next() {
		a, err := scanAgentRow(rows)
		if err != nil {
			return nil, err
		}
		agents = append(agents, *a)
	}
	return agents, nil
}

func (d *DB) ListAgentGroups() ([]string, error) {
	rows, err := d.conn.Query(`SELECT group_name FROM agents WHERE group_name != '' GROUP BY group_name ORDER BY group_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := []string{}
	for rows.Next() {
		var group string
		if err := rows.Scan(&group); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, nil
}

// ListAgentsFiltered returns agents with optional filters
func (d *DB) ListAgentsFiltered(status, group, search string, tags []string) ([]model.Agent, error) {
	query := `SELECT ` + agentCols + ` FROM agents WHERE 1=1`
	var args []interface{}

	if status != "" && status != "all" {
		query += " AND status = ?"
		args = append(args, status)
	}
	if group != "" {
		query += " AND group_name = ?"
		args = append(args, group)
	}
	if search != "" {
		s := "%" + search + "%"
		query += " AND (name LIKE ? OR hostname LIKE ? OR tags LIKE ? OR region LIKE ? OR country LIKE ? OR os LIKE ? OR uuid LIKE ?)"
		args = append(args, s, s, s, s, s, s, s)
	}
	if len(tags) > 0 {
		for _, t := range tags {
			query += " AND tags LIKE ?"
			args = append(args, "%"+t+"%")
		}
	}
	query += " ORDER BY id"

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var agents []model.Agent
	for rows.Next() {
		a, err := scanAgentRow(rows)
		if err != nil {
			return nil, err
		}
		agents = append(agents, *a)
	}
	return agents, nil
}

func (d *DB) MarkAgentsOffline() error {
	_, err := d.conn.Exec("UPDATE agents SET status='offline', updated_at=CURRENT_TIMESTAMP WHERE status='online' AND last_seen < datetime('now', '-2 minutes')")
	return err
}

// MarkAgentsOfflineAndReport flips stale agents to offline and returns their
// (id, hostname) so callers can emit lifecycle events. Stays a single
// transaction-free pair of statements; if the second one races a re-connect
// the agent simply gets a redundant offline event, which is acceptable.
func (d *DB) MarkAgentsOfflineAndReport() ([]struct {
	ID       int64
	Hostname string
}, error) {
	rows, err := d.conn.Query("SELECT id, hostname FROM agents WHERE status='online' AND last_seen < datetime('now', '-2 minutes')")
	if err != nil {
		return nil, err
	}
	type stale struct {
		ID       int64
		Hostname string
	}
	var out []struct {
		ID       int64
		Hostname string
	}
	for rows.Next() {
		var s stale
		if err := rows.Scan(&s.ID, &s.Hostname); err == nil {
			out = append(out, struct {
				ID       int64
				Hostname string
			}(s))
		}
	}
	rows.Close()
	if err := d.MarkAgentsOffline(); err != nil {
		return out, err
	}
	return out, nil
}

// --- Metrics ---
func (d *DB) GetLatestMetricsForAgents(agentIDs []int64) (map[int64]*model.Metric, error) {
	result := make(map[int64]*model.Metric, len(agentIDs))
	if len(agentIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(agentIDs))
	args := make([]interface{}, len(agentIDs))
	for i, id := range agentIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := `SELECT id, agent_id, cpu_percent, memory_total, memory_used, memory_percent, disk_total, disk_used, disk_percent, network_rx, network_tx, uptime, load_1, load_5, load_15, timestamp
		FROM (
			SELECT id, agent_id, cpu_percent, memory_total, memory_used, memory_percent, disk_total, disk_used, disk_percent, network_rx, network_tx, uptime, load_1, load_5, load_15, timestamp,
				ROW_NUMBER() OVER (PARTITION BY agent_id ORDER BY timestamp DESC, id DESC) AS rn
			FROM metrics
			WHERE agent_id IN (` + strings.Join(placeholders, ",") + `)
		)
		WHERE rn = 1`

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var m model.Metric
		if err := rows.Scan(&m.ID, &m.AgentID, &m.CPUPercent, &m.MemoryTotal, &m.MemoryUsed, &m.MemoryPercent, &m.DiskTotal, &m.DiskUsed, &m.DiskPercent, &m.NetworkRx, &m.NetworkTx, &m.Uptime, &m.Load1, &m.Load5, &m.Load15, &m.Timestamp); err != nil {
			return nil, err
		}
		mCopy := m
		result[m.AgentID] = &mCopy
	}
	return result, nil
}

func (d *DB) GetLatestAgentPingsForAgents(agentIDs []int64) (map[int64]*model.PingResult, error) {
	result := make(map[int64]*model.PingResult, len(agentIDs))
	if len(agentIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(agentIDs))
	args := make([]interface{}, len(agentIDs))
	for i, id := range agentIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := `SELECT id, target_id, agent_id, source_id, source_name, success, latency, COALESCE(error,''), timestamp
		FROM (
			SELECT id, target_id, agent_id, source_id, source_name, success, latency, error, timestamp,
				ROW_NUMBER() OVER (PARTITION BY agent_id ORDER BY timestamp DESC, id DESC) AS rn
			FROM ping_results
			WHERE agent_id IN (` + strings.Join(placeholders, ",") + `) AND success=1
		)
		WHERE rn = 1`

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var r model.PingResult
		if err := rows.Scan(&r.ID, &r.TargetID, &r.AgentID, &r.SourceID, &r.SourceName, &r.Success, &r.Latency, &r.Error, &r.Timestamp); err != nil {
			return nil, err
		}
		rCopy := r
		result[r.AgentID] = &rCopy
	}
	return result, nil
}

func (d *DB) InsertMetric(m *model.Metric) (int64, error) {
	r, err := d.conn.Exec(`INSERT INTO metrics (agent_id, cpu_percent, memory_total, memory_used, memory_percent, disk_total, disk_used, disk_percent, network_rx, network_tx, uptime, load_1, load_5, load_15, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.AgentID, m.CPUPercent, m.MemoryTotal, m.MemoryUsed, m.MemoryPercent, m.DiskTotal, m.DiskUsed, m.DiskPercent, m.NetworkRx, m.NetworkTx, m.Uptime, m.Load1, m.Load5, m.Load15, m.Timestamp)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

func (d *DB) GetLatestMetric(agentID int64) (*model.Metric, error) {
	m := &model.Metric{}
	err := d.conn.QueryRow(`SELECT id, agent_id, cpu_percent, memory_total, memory_used, memory_percent, disk_total, disk_used, disk_percent, network_rx, network_tx, uptime, load_1, load_5, load_15, timestamp
		FROM metrics WHERE agent_id = ? ORDER BY timestamp DESC LIMIT 1`, agentID).
		Scan(&m.ID, &m.AgentID, &m.CPUPercent, &m.MemoryTotal, &m.MemoryUsed, &m.MemoryPercent, &m.DiskTotal, &m.DiskUsed, &m.DiskPercent, &m.NetworkRx, &m.NetworkTx, &m.Uptime, &m.Load1, &m.Load5, &m.Load15, &m.Timestamp)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (d *DB) GetMetricsHistory(agentID int64, limit int) ([]model.Metric, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := d.conn.Query(`SELECT id, agent_id, cpu_percent, memory_total, memory_used, memory_percent, disk_total, disk_used, disk_percent, network_rx, network_tx, uptime, load_1, load_5, load_15, timestamp
		FROM metrics WHERE agent_id = ? ORDER BY timestamp DESC LIMIT ?`, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var metrics []model.Metric
	for rows.Next() {
		var m model.Metric
		if err := rows.Scan(&m.ID, &m.AgentID, &m.CPUPercent, &m.MemoryTotal, &m.MemoryUsed, &m.MemoryPercent, &m.DiskTotal, &m.DiskUsed, &m.DiskPercent, &m.NetworkRx, &m.NetworkTx, &m.Uptime, &m.Load1, &m.Load5, &m.Load15, &m.Timestamp); err != nil {
			return nil, err
		}
		metrics = append(metrics, m)
	}
	return metrics, nil
}

// --- Tokens ---
func (d *DB) CreateToken(name, token, tokenType string, capabilities []string, expiresAt *time.Time) (*model.Token, error) {
	capabilitiesJSON, err := json.Marshal(capabilities)
	if err != nil {
		return nil, err
	}

	r, err := d.conn.Exec("INSERT INTO tokens (name, token, type, capabilities, expires_at) VALUES (?, ?, ?, ?, ?)", name, token, tokenType, string(capabilitiesJSON), expiresAt)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return &model.Token{ID: id, Name: name, Token: token, Type: tokenType, Capabilities: capabilities, CreatedAt: time.Now(), ExpiresAt: expiresAt}, nil
}

func (d *DB) GetToken(token string) (*model.Token, error) {
	t := &model.Token{}
	var expiresAt sql.NullTime
	var capabilitiesJSON string
	err := d.conn.QueryRow("SELECT id, name, token, type, capabilities, created_at, expires_at FROM tokens WHERE token = ?", token).
		Scan(&t.ID, &t.Name, &t.Token, &t.Type, &capabilitiesJSON, &t.CreatedAt, &expiresAt)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(capabilitiesJSON), &t.Capabilities); err != nil {
		t.Capabilities = defaultCapabilities(t.Type)
	}
	if expiresAt.Valid {
		t.ExpiresAt = &expiresAt.Time
	}
	return t, nil
}

func (d *DB) ListTokens() ([]model.Token, error) {
	rows, err := d.conn.Query("SELECT id, name, token, type, capabilities, created_at, expires_at FROM tokens ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tokens []model.Token
	for rows.Next() {
		var t model.Token
		var expiresAt sql.NullTime
		var capabilitiesJSON string
		if err := rows.Scan(&t.ID, &t.Name, &t.Token, &t.Type, &capabilitiesJSON, &t.CreatedAt, &expiresAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(capabilitiesJSON), &t.Capabilities); err != nil {
			t.Capabilities = defaultCapabilities(t.Type)
		}
		if expiresAt.Valid {
			t.ExpiresAt = &expiresAt.Time
		}
		tokens = append(tokens, t)
	}
	return tokens, nil
}

func (d *DB) DeleteToken(id int64) error {
	_, err := d.conn.Exec("DELETE FROM tokens WHERE id = ?", id)
	return err
}

func defaultCapabilities(tokenType string) []string {
	if tokenType == model.TokenTypeFull {
		return []string{"admin"}
	}
	if tokenType == model.TokenTypeRestricted {
		return []string{"kv:read"}
	}
	return []string{}
}

// --- KV ---
func (d *DB) SetKV(key string, value string) error {
	if key == "" {
		return fmt.Errorf("kv key cannot be empty")
	}

	_, err := d.conn.Exec(`INSERT INTO yumi_kv (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=CURRENT_TIMESTAMP`, key, value)
	return err
}

func (d *DB) GetKV(key string) (string, error) {
	if key == "" {
		return "", fmt.Errorf("kv key cannot be empty")
	}

	var value string
	err := d.conn.QueryRow("SELECT value FROM yumi_kv WHERE key = ?", key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// DeleteKV removes a key. No-op if the key doesn't exist.
func (d *DB) DeleteKV(key string) error {
	if key == "" {
		return fmt.Errorf("kv key cannot be empty")
	}
	_, err := d.conn.Exec("DELETE FROM yumi_kv WHERE key = ?", key)
	return err
}

// ListKVByPrefix returns up to `limit` keys starting with `prefix`. The
// trailing prefix-only is included; useful for tenant-scoped scans where
// the worker passes the namespaced prefix and gets just its own keys.
func (d *DB) ListKVByPrefix(prefix string, limit int) ([]string, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	rows, err := d.conn.Query("SELECT key FROM yumi_kv WHERE key LIKE ? ORDER BY key LIMIT ?", prefix+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0, 16)
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, nil
}

// --- Ping Targets ---
func (d *DB) ListPingTargetBriefs() ([]model.PingTargetBrief, error) {
	rows, err := d.conn.Query(`SELECT id, host, port, type, interval, timeout FROM ping_targets ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	briefs := []model.PingTargetBrief{}
	for rows.Next() {
		var t model.PingTargetBrief
		if err := rows.Scan(&t.ID, &t.Host, &t.Port, &t.Type, &t.Interval, &t.Timeout); err != nil {
			return nil, err
		}
		briefs = append(briefs, t)
	}
	return briefs, nil
}

func (d *DB) ListPingTargets() ([]model.PingTarget, error) {
	rows, err := d.conn.Query(`SELECT id, name, host, port, type, interval, timeout, status, last_latency, last_checked, created_at, updated_at FROM ping_targets ORDER BY id`)
	if err != nil {
		return nil, err
	}
	var targets []model.PingTarget
	for rows.Next() {
		var t model.PingTarget
		var lastChecked sql.NullTime
		if err := rows.Scan(&t.ID, &t.Name, &t.Host, &t.Port, &t.Type, &t.Interval, &t.Timeout, &t.Status, &t.LastLatency, &lastChecked, &t.CreatedAt, &t.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		if lastChecked.Valid {
			t.LastChecked = &lastChecked.Time
		}
		targets = append(targets, t)
	}
	rows.Close()

	// Fetch sources separately to avoid nested queries on the same connection
	for i := range targets {
		sources, _ := d.GetPingSources(targets[i].ID)
		targets[i].Sources = sources
	}
	return targets, nil
}

func (d *DB) GetPingTarget(id int64) (*model.PingTarget, error) {
	t := &model.PingTarget{}
	var lastChecked sql.NullTime
	err := d.conn.QueryRow(`SELECT id, name, host, port, type, interval, timeout, status, last_latency, last_checked, created_at, updated_at FROM ping_targets WHERE id=?`, id).
		Scan(&t.ID, &t.Name, &t.Host, &t.Port, &t.Type, &t.Interval, &t.Timeout, &t.Status, &t.LastLatency, &lastChecked, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if lastChecked.Valid {
		t.LastChecked = &lastChecked.Time
	}
	// Fetch sources after Scan completes to avoid nested query on the same connection
	sources, _ := d.GetPingSources(t.ID)
	t.Sources = sources
	return t, nil
}

func (d *DB) CreatePingTarget(name, host, ptype string, port, interval, timeout int) (*model.PingTarget, error) {
	now := time.Now()
	r, err := d.conn.Exec(`INSERT INTO ping_targets (name, host, port, type, interval, timeout, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, 'unknown', ?, ?)`,
		name, host, port, ptype, interval, timeout, now, now)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()

	// Auto-create default source
	d.conn.Exec(`INSERT INTO ping_sources (target_id, name, region, status) VALUES (?, 'Default', '', 'unknown')`, id)

	return &model.PingTarget{ID: id, Name: name, Host: host, Port: port, Type: ptype, Interval: interval, Timeout: timeout, Status: "unknown", CreatedAt: now, UpdatedAt: now}, nil
}

func (d *DB) UpdatePingTarget(id int64, name, host, ptype string, port, interval, timeout int) (*model.PingTarget, error) {
	_, err := d.conn.Exec(`UPDATE ping_targets SET name=?, host=?, port=?, type=?, interval=?, timeout=?, updated_at=? WHERE id=?`,
		name, host, port, ptype, interval, timeout, time.Now(), id)
	if err != nil {
		return nil, err
	}
	return d.GetPingTarget(id)
}

func (d *DB) DeletePingTarget(id int64) error {
	d.conn.Exec("DELETE FROM ping_results WHERE target_id = ?", id)
	d.conn.Exec("DELETE FROM ping_sources WHERE target_id = ?", id)
	_, err := d.conn.Exec("DELETE FROM ping_targets WHERE id = ?", id)
	return err
}

func (d *DB) UpdatePingTargetStatus(id int64, status string, latency float64) error {
	now := time.Now()
	_, err := d.conn.Exec(`UPDATE ping_targets SET status=?, last_latency=?, last_checked=?, updated_at=? WHERE id=?`,
		status, latency, now, now, id)
	return err
}

// --- Ping Sources ---
func (d *DB) GetPingSources(targetID int64) ([]model.PingSource, error) {
	rows, err := d.conn.Query(`SELECT id, target_id, name, region, status, latency, last_check FROM ping_sources WHERE target_id=? ORDER BY id`, targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sources []model.PingSource
	for rows.Next() {
		var s model.PingSource
		var lc sql.NullTime
		if err := rows.Scan(&s.ID, &s.TargetID, &s.Name, &s.Region, &s.Status, &s.Latency, &lc); err != nil {
			return nil, err
		}
		if lc.Valid {
			s.LastCheck = &lc.Time
		}
		sources = append(sources, s)
	}
	return sources, nil
}

func (d *DB) CreatePingSource(targetID int64, name, region string) (*model.PingSource, error) {
	r, err := d.conn.Exec(`INSERT INTO ping_sources (target_id, name, region, status) VALUES (?, ?, ?, 'unknown')`, targetID, name, region)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return &model.PingSource{ID: id, TargetID: targetID, Name: name, Region: region, Status: "unknown"}, nil
}

func (d *DB) DeletePingSource(id int64) error {
	d.conn.Exec("DELETE FROM ping_results WHERE source_id = ?", id)
	_, err := d.conn.Exec("DELETE FROM ping_sources WHERE id = ?", id)
	return err
}

// --- Ping Results ---
func (d *DB) InsertPingResult(r *model.PingResult) (int64, error) {
	res, err := d.conn.Exec(`INSERT INTO ping_results (target_id, agent_id, source_id, source_name, success, latency, error, timestamp) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		r.TargetID, r.AgentID, r.SourceID, r.SourceName, r.Success, r.Latency, r.Error, r.Timestamp)
	if err != nil {
		return 0, err
	}
	if r.AgentID == 0 {
		status := "down"
		if r.Success {
			status = "up"
		}
		d.conn.Exec(`UPDATE ping_targets SET status=?, last_latency=?, last_checked=?, updated_at=? WHERE id=?`, status, r.Latency, r.Timestamp, r.Timestamp, r.TargetID)
		if r.SourceID > 0 {
			d.conn.Exec(`UPDATE ping_sources SET status=?, latency=?, last_check=? WHERE id=?`, status, r.Latency, r.Timestamp, r.SourceID)
		}
	}
	return res.LastInsertId()
}

func (d *DB) GetLatestAgentPing(agentID int64) (*model.PingResult, error) {
	r := &model.PingResult{}
	err := d.conn.QueryRow(`SELECT id, target_id, agent_id, source_id, source_name, success, latency, COALESCE(error,''), timestamp
		FROM ping_results WHERE agent_id=? AND success=1 ORDER BY timestamp DESC LIMIT 1`, agentID).
		Scan(&r.ID, &r.TargetID, &r.AgentID, &r.SourceID, &r.SourceName, &r.Success, &r.Latency, &r.Error, &r.Timestamp)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (d *DB) GetLatestNodePingResults(agentID int64) (map[int64]model.PingResult, error) {
	rows, err := d.conn.Query(`SELECT pr.id, pr.target_id, pr.agent_id, pr.source_id, pr.source_name, pr.success, pr.latency, COALESCE(pr.error,''), pr.timestamp
		FROM ping_results pr
		JOIN (
			SELECT target_id, MAX(timestamp) AS max_ts
			FROM ping_results
			WHERE agent_id=?
			GROUP BY target_id
		) latest ON latest.target_id = pr.target_id AND latest.max_ts = pr.timestamp
		WHERE pr.agent_id=?`, agentID, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := map[int64]model.PingResult{}
	for rows.Next() {
		var r model.PingResult
		if err := rows.Scan(&r.ID, &r.TargetID, &r.AgentID, &r.SourceID, &r.SourceName, &r.Success, &r.Latency, &r.Error, &r.Timestamp); err != nil {
			return nil, err
		}
		results[r.TargetID] = r
	}
	return results, nil
}

func (d *DB) GetNodePingTargetStatuses(agentID int64) ([]model.NodePingTargetStatus, error) {
	targets, err := d.ListPingTargets()
	if err != nil {
		return nil, err
	}
	latest, err := d.GetLatestNodePingResults(agentID)
	if err != nil {
		return nil, err
	}

	statuses := make([]model.NodePingTargetStatus, 0, len(targets))
	for _, target := range targets {
		status := model.NodePingTargetStatus{
			TargetID: target.ID,
			Name:     target.Name,
		}
		if result, ok := latest[target.ID]; ok {
			status.Success = result.Success
			status.Latency = result.Latency
			status.Error = result.Error
			status.Timestamp = result.Timestamp.Format(time.RFC3339)
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}

func (d *DB) GetPingResults(targetID int64, limit int) ([]model.PingResult, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := d.conn.Query(`SELECT id, target_id, agent_id, source_id, source_name, success, latency, COALESCE(error,''), timestamp FROM ping_results WHERE target_id=? ORDER BY timestamp DESC LIMIT ?`, targetID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []model.PingResult
	for rows.Next() {
		var r model.PingResult
		if err := rows.Scan(&r.ID, &r.TargetID, &r.AgentID, &r.SourceID, &r.SourceName, &r.Success, &r.Latency, &r.Error, &r.Timestamp); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, nil
}

// GetPingChartData returns latency data points for chart rendering (last N minutes)
func (d *DB) GetPingChartData(targetID int64, agentID int64, minutes int, limit int) ([]model.PingChartPoint, error) {
	if minutes <= 0 {
		minutes = 60
	}
	if limit <= 0 {
		limit = 300
	}
	cutoff := time.Now().Add(-time.Duration(minutes) * time.Minute)
	return d.queryChartPoints(targetID, agentID, cutoff, limit)
}

func (d *DB) queryChartPoints(targetID int64, agentID int64, cutoff time.Time, limit int) ([]model.PingChartPoint, error) {
	var rows *sql.Rows
	var err error
	if agentID > 0 {
		rows, err = d.conn.Query(`SELECT source_name, latency, timestamp FROM ping_results WHERE target_id=? AND agent_id=? AND timestamp > ? ORDER BY timestamp ASC LIMIT ?`, targetID, agentID, cutoff, limit)
	} else {
		rows, err = d.conn.Query(`SELECT source_name, latency, timestamp FROM ping_results WHERE target_id=? AND agent_id=0 AND timestamp > ? ORDER BY timestamp ASC LIMIT ?`, targetID, cutoff, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := []model.PingChartPoint{}
	seen := map[string]map[string]float64{}
	var timestamps []string
	for rows.Next() {
		var source string
		var lat float64
		var ts time.Time
		if err := rows.Scan(&source, &lat, &ts); err != nil {
			continue
		}
		key := ts.Format("15:04:05")
		if seen[key] == nil {
			seen[key] = map[string]float64{}
			timestamps = append(timestamps, key)
		}
		seen[key][source] = lat
	}
	for _, ts := range timestamps {
		points = append(points, model.PingChartPoint{Timestamp: ts, Values: seen[ts]})
	}
	return points, nil
}

// --- Site Settings ---

func (d *DB) GetSiteSettings() (map[string]string, error) {
	rows, err := d.conn.Query("SELECT key, value FROM site_settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	settings := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		settings[k] = v
	}
	return settings, nil
}

func (d *DB) UpdateSiteSettings(settings map[string]string) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare("INSERT INTO site_settings (key, value, updated_at) VALUES (?, ?, ?) ON CONFLICT(key) DO UPDATE SET value=?, updated_at=?")
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now()
	for k, v := range settings {
		if _, err := stmt.Exec(k, v, now, v, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) GetSiteSetting(key string) (string, error) {
	var value string
	err := d.conn.QueryRow("SELECT value FROM site_settings WHERE key=?", key).Scan(&value)
	return value, err
}

func (d *DB) SetSiteSetting(key, value string) error {
	now := time.Now()
	_, err := d.conn.Exec("INSERT INTO site_settings (key, value, updated_at) VALUES (?, ?, ?) ON CONFLICT(key) DO UPDATE SET value=?, updated_at=?",
		key, value, now, value, now)
	return err
}

func (d *DB) DeleteSiteSetting(key string) error {
	_, err := d.conn.Exec("DELETE FROM site_settings WHERE key = ?", key)
	return err
}

// --- Telegram Bots ---

var telegramBotCols = `id, name, bot_username, owner_username, chat_id, api_token, enabled, alert_enabled, alert_cpu, alert_memory, alert_disk, offline_minutes, notify_recovery, last_test_at, last_error, created_at, updated_at`

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func tokenPreview(token string) string {
	if token == "" {
		return ""
	}
	if len(token) <= 10 {
		return "••••"
	}
	return token[:4] + "••••" + token[len(token)-6:]
}

func scanTelegramBot(scanner interface{ Scan(...interface{}) error }) (*model.TelegramBot, error) {
	b := &model.TelegramBot{}
	var enabled int
	var alertEnabled int
	var notifyRecovery int
	var lastTestAt sql.NullTime
	err := scanner.Scan(&b.ID, &b.Name, &b.BotUsername, &b.OwnerUsername, &b.ChatID, &b.APIToken, &enabled, &alertEnabled, &b.AlertCPU, &b.AlertMemory, &b.AlertDisk, &b.OfflineMinutes, &notifyRecovery, &lastTestAt, &b.LastError, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	b.Enabled = enabled != 0
	b.AlertEnabled = alertEnabled != 0
	b.NotifyRecovery = notifyRecovery != 0
	b.TokenPreview = tokenPreview(b.APIToken)
	if lastTestAt.Valid {
		b.LastTestAt = &lastTestAt.Time
	}
	return b, nil
}

func (d *DB) ListTelegramBots() ([]model.TelegramBot, error) {
	rows, err := d.conn.Query(`SELECT ` + telegramBotCols + ` FROM telegram_bots ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bots []model.TelegramBot
	for rows.Next() {
		bot, err := scanTelegramBot(rows)
		if err != nil {
			return nil, err
		}
		bots = append(bots, *bot)
	}
	return bots, nil
}

func (d *DB) GetTelegramBot(id int64) (*model.TelegramBot, error) {
	return scanTelegramBot(d.conn.QueryRow(`SELECT `+telegramBotCols+` FROM telegram_bots WHERE id = ?`, id))
}

func (d *DB) CreateTelegramBot(name, botUsername, ownerUsername, chatID, apiToken string, enabled, alertEnabled bool, alertCPU, alertMemory, alertDisk float64, offlineMinutes int, notifyRecovery bool) (*model.TelegramBot, error) {
	now := time.Now()
	r, err := d.conn.Exec(`INSERT INTO telegram_bots (name, bot_username, owner_username, chat_id, api_token, enabled, alert_enabled, alert_cpu, alert_memory, alert_disk, offline_minutes, notify_recovery, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		name, botUsername, ownerUsername, chatID, apiToken, boolToInt(enabled), boolToInt(alertEnabled), alertCPU, alertMemory, alertDisk, offlineMinutes, boolToInt(notifyRecovery), now, now)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return d.GetTelegramBot(id)
}

func (d *DB) UpdateTelegramBot(id int64, name, botUsername, ownerUsername, chatID, apiToken string, updateToken bool, enabled, alertEnabled bool, alertCPU, alertMemory, alertDisk float64, offlineMinutes int, notifyRecovery bool) (*model.TelegramBot, error) {
	now := time.Now()
	if updateToken {
		_, err := d.conn.Exec(`UPDATE telegram_bots SET name=?, bot_username=?, owner_username=?, chat_id=?, api_token=?, enabled=?, alert_enabled=?, alert_cpu=?, alert_memory=?, alert_disk=?, offline_minutes=?, notify_recovery=?, updated_at=? WHERE id=?`,
			name, botUsername, ownerUsername, chatID, apiToken, boolToInt(enabled), boolToInt(alertEnabled), alertCPU, alertMemory, alertDisk, offlineMinutes, boolToInt(notifyRecovery), now, id)
		if err != nil {
			return nil, err
		}
	} else {
		_, err := d.conn.Exec(`UPDATE telegram_bots SET name=?, bot_username=?, owner_username=?, chat_id=?, enabled=?, alert_enabled=?, alert_cpu=?, alert_memory=?, alert_disk=?, offline_minutes=?, notify_recovery=?, updated_at=? WHERE id=?`,
			name, botUsername, ownerUsername, chatID, boolToInt(enabled), boolToInt(alertEnabled), alertCPU, alertMemory, alertDisk, offlineMinutes, boolToInt(notifyRecovery), now, id)
		if err != nil {
			return nil, err
		}
	}
	return d.GetTelegramBot(id)
}

func (d *DB) DeleteTelegramBot(id int64) error {
	_, err := d.conn.Exec("DELETE FROM telegram_bots WHERE id = ?", id)
	return err
}

func (d *DB) MarkTelegramBotTestResult(id int64, errMsg string) (*model.TelegramBot, error) {
	_, err := d.conn.Exec(`UPDATE telegram_bots SET last_test_at=?, last_error=?, updated_at=? WHERE id=?`, time.Now(), errMsg, time.Now(), id)
	if err != nil {
		return nil, err
	}
	return d.GetTelegramBot(id)
}

var telegramBotCommandCols = `id, bot_id, command, description, response, enabled, sort_order, created_at, updated_at`

func scanTelegramBotCommand(scanner interface{ Scan(...interface{}) error }) (*model.TelegramBotCommand, error) {
	cmd := &model.TelegramBotCommand{}
	var enabled int
	err := scanner.Scan(&cmd.ID, &cmd.BotID, &cmd.Command, &cmd.Description, &cmd.Response, &enabled, &cmd.SortOrder, &cmd.CreatedAt, &cmd.UpdatedAt)
	if err != nil {
		return nil, err
	}
	cmd.Enabled = enabled != 0
	return cmd, nil
}

func (d *DB) ListTelegramBotCommands(botID int64) ([]model.TelegramBotCommand, error) {
	rows, err := d.conn.Query(`SELECT `+telegramBotCommandCols+` FROM telegram_bot_commands WHERE bot_id = ? ORDER BY sort_order, command`, botID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var commands []model.TelegramBotCommand
	for rows.Next() {
		cmd, err := scanTelegramBotCommand(rows)
		if err != nil {
			return nil, err
		}
		commands = append(commands, *cmd)
	}
	return commands, nil
}

func (d *DB) GetTelegramBotCommand(botID, commandID int64) (*model.TelegramBotCommand, error) {
	return scanTelegramBotCommand(d.conn.QueryRow(`SELECT `+telegramBotCommandCols+` FROM telegram_bot_commands WHERE bot_id = ? AND id = ?`, botID, commandID))
}

func (d *DB) GetTelegramBotCommandByName(botID int64, command string) (*model.TelegramBotCommand, error) {
	return scanTelegramBotCommand(d.conn.QueryRow(`SELECT `+telegramBotCommandCols+` FROM telegram_bot_commands WHERE bot_id = ? AND command = ?`, botID, command))
}

func (d *DB) CreateTelegramBotCommand(botID int64, command, description, response string, enabled bool, sortOrder int) (*model.TelegramBotCommand, error) {
	now := time.Now()
	r, err := d.conn.Exec(`INSERT INTO telegram_bot_commands (bot_id, command, description, response, enabled, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		botID, command, description, response, boolToInt(enabled), sortOrder, now, now)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return d.GetTelegramBotCommand(botID, id)
}

func (d *DB) UpdateTelegramBotCommand(botID, commandID int64, command, description, response string, enabled bool, sortOrder int) (*model.TelegramBotCommand, error) {
	_, err := d.conn.Exec(`UPDATE telegram_bot_commands SET command=?, description=?, response=?, enabled=?, sort_order=?, updated_at=? WHERE bot_id=? AND id=?`,
		command, description, response, boolToInt(enabled), sortOrder, time.Now(), botID, commandID)
	if err != nil {
		return nil, err
	}
	return d.GetTelegramBotCommand(botID, commandID)
}

func (d *DB) DeleteTelegramBotCommand(botID, commandID int64) error {
	_, err := d.conn.Exec(`DELETE FROM telegram_bot_commands WHERE bot_id = ? AND id = ?`, botID, commandID)
	return err
}

func (d *DB) SeedTelegramBotCommands(botID int64, commands []model.TelegramBotCommand) error {
	now := time.Now()
	for _, cmd := range commands {
		_, err := d.conn.Exec(`INSERT OR IGNORE INTO telegram_bot_commands (bot_id, command, description, response, enabled, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			botID, cmd.Command, cmd.Description, cmd.Response, boolToInt(cmd.Enabled), cmd.SortOrder, now, now)
		if err != nil {
			return err
		}
	}
	return nil
}

// --- Cleanup ---
func (d *DB) CleanOldMetrics(retentionHours int) error {
	_, err := d.conn.Exec("DELETE FROM metrics WHERE timestamp < datetime('now', ?)", fmt.Sprintf("-%d hours", retentionHours))
	return err
}

func (d *DB) CleanOldPingResults(retentionHours int) error {
	_, err := d.conn.Exec("DELETE FROM ping_results WHERE timestamp < datetime('now', ?)", fmt.Sprintf("-%d hours", retentionHours))
	return err
}

// --- Stats ---
func (d *DB) GetSystemStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	var n int

	if err := d.conn.QueryRow("SELECT COUNT(*) FROM agents").Scan(&n); err != nil {
		return nil, err
	}
	stats["total_agents"] = n

	if err := d.conn.QueryRow("SELECT COUNT(*) FROM agents WHERE status='online'").Scan(&n); err != nil {
		return nil, err
	}
	stats["online_agents"] = n

	if err := d.conn.QueryRow("SELECT COUNT(*) FROM metrics").Scan(&n); err != nil {
		return nil, err
	}
	stats["total_metrics"] = n

	if err := d.conn.QueryRow("SELECT COUNT(*) FROM ping_targets").Scan(&n); err != nil {
		return nil, err
	}
	stats["ping_targets"] = n

	return stats, nil
}

// --- OAuth Admins ---
func (d *DB) IsOAuthAdmin(provider, identifier string) (bool, error) {
	var count int
	err := d.conn.QueryRow("SELECT COUNT(*) FROM oauth_admins WHERE provider = ? AND identifier = ?", provider, identifier).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (d *DB) AddOAuthAdmin(provider, identifier string, addedBy int64) (*model.OAuthAdmin, error) {
	r, err := d.conn.Exec("INSERT OR IGNORE INTO oauth_admins (provider, identifier, added_by) VALUES (?, ?, ?)", provider, identifier, addedBy)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return &model.OAuthAdmin{ID: id, Provider: provider, Identifier: identifier, AddedBy: addedBy, CreatedAt: time.Now()}, nil
}

func (d *DB) ListOAuthAdmins() ([]model.OAuthAdmin, error) {
	rows, err := d.conn.Query("SELECT id, provider, identifier, added_by, created_at FROM oauth_admins ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var admins []model.OAuthAdmin
	for rows.Next() {
		var a model.OAuthAdmin
		if err := rows.Scan(&a.ID, &a.Provider, &a.Identifier, &a.AddedBy, &a.CreatedAt); err != nil {
			return nil, err
		}
		admins = append(admins, a)
	}
	return admins, nil
}

func (d *DB) RemoveOAuthAdmin(id int64) error {
	_, err := d.conn.Exec("DELETE FROM oauth_admins WHERE id = ?", id)
	return err
}

// --- OAuth Users ---
func (d *DB) GetUserByOAuth(provider, oauthID string) (*model.User, error) {
	u := &model.User{}
	err := d.conn.QueryRow("SELECT id, username, password_hash, oauth_provider, oauth_id, email, avatar_url, created_at FROM users WHERE oauth_provider = ? AND oauth_id = ?", provider, oauthID).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.OAuthProvider, &u.OAuthID, &u.Email, &u.AvatarURL, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (d *DB) CreateOAuthUser(username, email, avatarURL, provider, oauthID string) (*model.User, error) {
	r, err := d.conn.Exec("INSERT INTO users (username, password_hash, oauth_provider, oauth_id, email, avatar_url) VALUES (?, '', ?, ?, ?, ?)", username, provider, oauthID, email, avatarURL)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	return &model.User{ID: id, Username: username, Email: email, AvatarURL: avatarURL, OAuthProvider: provider, OAuthID: oauthID, CreatedAt: time.Now()}, nil
}
