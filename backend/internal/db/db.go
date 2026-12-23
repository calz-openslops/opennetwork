package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	DefaultDatabaseURL     = "postgres://opennetwork:opennetwork@localhost:5432/opennetwork?sslmode=disable"
	DefaultTestDatabaseURL = "postgres://opennetwork:opennetwork@localhost:5432/opennetwork_test?sslmode=disable"
)

// Conn wraps *sql.DB (backed by pgx/v5/stdlib) and transparently rebinds `?`
// positional placeholders to PostgreSQL `$1, $2, ...` placeholders.
type Conn struct {
	sqlDB *sql.DB
}

// Tx wraps *sql.Tx with the same `?` -> `$N` placeholder rebinding.
type Tx struct {
	tx *sql.Tx
}

var (
	DB   *Conn
	Pool *pgxpool.Pool
)

// Rebind converts `?` placeholders (outside single-quoted string literals) to `$1, $2, ...`.
func Rebind(query string) string {
	if !strings.ContainsRune(query, '?') {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	inSingleQuote := false
	argIdx := 1
	for i := 0; i < len(query); i++ {
		ch := query[i]
		if ch == '\'' {
			b.WriteByte(ch)
			if inSingleQuote {
				// Handle escaped single quote ''
				if i+1 < len(query) && query[i+1] == '\'' {
					i++
					b.WriteByte('\'')
				} else {
					inSingleQuote = false
				}
			} else {
				inSingleQuote = true
			}
			continue
		}
		if ch == '?' && !inSingleQuote {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(argIdx))
			argIdx++
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func (c *Conn) Exec(query string, args ...any) (sql.Result, error) {
	return c.sqlDB.Exec(Rebind(query), args...)
}

func (c *Conn) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return c.sqlDB.ExecContext(ctx, Rebind(query), args...)
}

func (c *Conn) Query(query string, args ...any) (*sql.Rows, error) {
	return c.sqlDB.Query(Rebind(query), args...)
}

func (c *Conn) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return c.sqlDB.QueryContext(ctx, Rebind(query), args...)
}

func (c *Conn) QueryRow(query string, args ...any) *sql.Row {
	return c.sqlDB.QueryRow(Rebind(query), args...)
}

func (c *Conn) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return c.sqlDB.QueryRowContext(ctx, Rebind(query), args...)
}

func (c *Conn) Begin() (*Tx, error) {
	tx, err := c.sqlDB.Begin()
	if err != nil {
		return nil, err
	}
	return &Tx{tx: tx}, nil
}

func (c *Conn) Ping() error {
	return c.sqlDB.Ping()
}

func (c *Conn) Close() error {
	return c.sqlDB.Close()
}

func (c *Conn) Raw() *sql.DB {
	return c.sqlDB
}

func (t *Tx) Exec(query string, args ...any) (sql.Result, error) {
	return t.tx.Exec(Rebind(query), args...)
}

func (t *Tx) Query(query string, args ...any) (*sql.Rows, error) {
	return t.tx.Query(Rebind(query), args...)
}

func (t *Tx) QueryRow(query string, args ...any) *sql.Row {
	return t.tx.QueryRow(Rebind(query), args...)
}

func (t *Tx) Prepare(query string) (*sql.Stmt, error) {
	return t.tx.Prepare(Rebind(query))
}

func (t *Tx) Commit() error {
	return t.tx.Commit()
}

func (t *Tx) Rollback() error {
	return t.tx.Rollback()
}

// IsUniqueViolation reports whether err is a PostgreSQL unique constraint violation (SQLSTATE 23505).
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "23505") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "UNIQUE")
}

// InitFromEnv connects to PostgreSQL (DATABASE_URL) and Redis (REDIS_ADDR),
// runs schema initialization, and prepares connection pools.
func InitFromEnv() {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		dsn = DefaultDatabaseURL
	}
	InitPostgres(dsn)
	InitRedisFromEnv()
}

// InitPostgres connects to PostgreSQL with startup retries and ensures all tables exist.
func InitPostgres(dsn string) {
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Failed to initialize PostgreSQL driver: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	var pingErr error
	for attempt := 1; attempt <= 15; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		pingErr = sqlDB.PingContext(ctx)
		cancel()
		if pingErr == nil {
			break
		}
		log.Printf("[DB] Waiting for PostgreSQL (attempt %d/15): %v", attempt, pingErr)
		time.Sleep(2 * time.Second)
	}
	if pingErr != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", pingErr)
	}

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("Failed to parse PostgreSQL pool config: %v", err)
	}
	poolCfg.MaxConns = 25
	poolCfg.MinConns = 2
	poolCfg.MaxConnLifetime = 30 * time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	cancel()
	if err != nil {
		log.Fatalf("Failed to create pgxpool: %v", err)
	}

	DB = &Conn{sqlDB: sqlDB}
	Pool = pool

	var pgVersion string
	_ = DB.QueryRow("SHOW server_version").Scan(&pgVersion)
	log.Printf("[DB] Connected to PostgreSQL %s", pgVersion)

	createTables()
}

// InitTestDB resets the public schema in the test PostgreSQL database and creates all tables.
// Used exclusively by automated tests.
func InitTestDB() error {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if dsn == "" {
		dsn = DefaultTestDatabaseURL
	}
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open test postgres: %w", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("ping test postgres (%s): %w", dsn, err)
	}

	if _, err := sqlDB.Exec("DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public;"); err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("reset test schema: %w", err)
	}

	DB = &Conn{sqlDB: sqlDB}
	Pool = nil
	Redis = nil
	createTables()
	return nil
}

// Close shuts down PostgreSQL and Redis connections cleanly.
func Close() {
	if Pool != nil {
		Pool.Close()
		Pool = nil
	}
	if DB != nil {
		_ = DB.Close()
		DB = nil
	}
	CloseRedis()
}

func createTables() {
	stmts := []struct {
		name string
		sql  string
	}{
		{"users", `
			CREATE TABLE IF NOT EXISTS users (
				id BIGSERIAL PRIMARY KEY,
				username TEXT UNIQUE NOT NULL,
				password_hash TEXT NOT NULL,
				role TEXT NOT NULL,
				totp_secret TEXT NOT NULL DEFAULT '',
				totp_pending_secret TEXT NOT NULL DEFAULT '',
				totp_enabled INTEGER NOT NULL DEFAULT 0
			);`},
		{"user_backup_codes", `
			CREATE TABLE IF NOT EXISTS user_backup_codes (
				id BIGSERIAL PRIMARY KEY,
				user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				code_hash TEXT NOT NULL,
				used INTEGER NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_user_backup_codes_user ON user_backup_codes(user_id);`},
		{"two_factor_challenges", `
			CREATE TABLE IF NOT EXISTS two_factor_challenges (
				token TEXT PRIMARY KEY,
				user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				attempts INTEGER NOT NULL DEFAULT 0,
				expires_at TIMESTAMPTZ NOT NULL
			);
			CREATE INDEX IF NOT EXISTS idx_2fa_challenges_expires ON two_factor_challenges(expires_at);`},
		{"sessions", `
			CREATE TABLE IF NOT EXISTS sessions (
				token TEXT PRIMARY KEY,
				user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				expires_at TIMESTAMPTZ NOT NULL
			);
			CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
			CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);`},
		{"hosts", `
			CREATE TABLE IF NOT EXISTS hosts (
				id BIGSERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				ip TEXT NOT NULL UNIQUE,
				community TEXT NOT NULL DEFAULT '',
				enabled INTEGER NOT NULL DEFAULT 1,
				snmp_version TEXT NOT NULL DEFAULT 'v2c',
				snmp_port INTEGER NOT NULL DEFAULT 161,
				snmp_v3_security_level TEXT NOT NULL DEFAULT 'noAuthNoPriv',
				snmp_v3_username TEXT NOT NULL DEFAULT '',
				snmp_v3_auth_protocol TEXT NOT NULL DEFAULT 'SHA',
				snmp_v3_auth_password TEXT NOT NULL DEFAULT '',
				snmp_v3_priv_protocol TEXT NOT NULL DEFAULT 'AES',
				snmp_v3_priv_password TEXT NOT NULL DEFAULT '',
				device_template TEXT NOT NULL DEFAULT 'auto'
			);`},
		{"interfaces", `
			CREATE TABLE IF NOT EXISTS interfaces (
				id BIGSERIAL PRIMARY KEY,
				host_id BIGINT REFERENCES hosts(id) ON DELETE CASCADE,
				index_num INTEGER NOT NULL,
				name TEXT NOT NULL,
				monitoring INTEGER NOT NULL DEFAULT 0,
				UNIQUE(host_id, index_num)
			);
			CREATE INDEX IF NOT EXISTS idx_interfaces_host_id ON interfaces(host_id);`},
		{"metrics", `
			CREATE TABLE IF NOT EXISTS metrics (
				id BIGSERIAL PRIMARY KEY,
				interface_id BIGINT REFERENCES interfaces(id) ON DELETE CASCADE,
				download_mbps DOUBLE PRECISION NOT NULL,
				upload_mbps DOUBLE PRECISION NOT NULL,
				timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_metrics_interface_time ON metrics(interface_id, timestamp);`},
		{"settings", `
			CREATE TABLE IF NOT EXISTS settings (
				key TEXT PRIMARY KEY,
				value TEXT
			);`},
		{"alert_rules", `
			CREATE TABLE IF NOT EXISTS alert_rules (
				id BIGSERIAL PRIMARY KEY,
				host_id BIGINT NOT NULL REFERENCES hosts(id) ON DELETE CASCADE,
				port TEXT NOT NULL,
				direction TEXT NOT NULL,
				alert_threshold_mbps DOUBLE PRECISION NOT NULL,
				alert_duration_mins INTEGER NOT NULL,
				alert_template TEXT,
				recovery_threshold_mbps DOUBLE PRECISION NOT NULL,
				recovery_duration_mins INTEGER NOT NULL,
				recovery_template TEXT,
				alert_cap INTEGER NOT NULL DEFAULT 1,
				enabled INTEGER NOT NULL DEFAULT 1
			);`},
		{"user_dashboards", `
			CREATE TABLE IF NOT EXISTS user_dashboards (
				user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
				config_json TEXT
			);`},
		{"dashboards", `
			CREATE TABLE IF NOT EXISTS dashboards (
				id BIGSERIAL PRIMARY KEY,
				owner_user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
				name TEXT NOT NULL,
				config_json TEXT NOT NULL DEFAULT '{}',
				is_default INTEGER NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_dashboards_owner ON dashboards(owner_user_id);
			CREATE UNIQUE INDEX IF NOT EXISTS idx_dashboards_single_default ON dashboards(is_default) WHERE is_default = 1;`},
		{"user_dashboard_prefs", `
			CREATE TABLE IF NOT EXISTS user_dashboard_prefs (
				user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
				primary_dashboard_id BIGINT REFERENCES dashboards(id) ON DELETE SET NULL
			);`},
		{"ping_groups", `
			CREATE TABLE IF NOT EXISTS ping_groups (
				id BIGSERIAL PRIMARY KEY,
				name TEXT NOT NULL UNIQUE,
				description TEXT NOT NULL DEFAULT '',
				color TEXT NOT NULL DEFAULT '#10b981',
				alert_mode TEXT NOT NULL DEFAULT 'individual',
				alert_cap INTEGER NOT NULL DEFAULT 1,
				alerts_sent INTEGER NOT NULL DEFAULT 0,
				in_outage INTEGER NOT NULL DEFAULT 0,
				outage_since TEXT NOT NULL DEFAULT '',
				sort_order INTEGER NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);`},
		{"ping_monitors", `
			CREATE TABLE IF NOT EXISTS ping_monitors (
				id BIGSERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				host TEXT NOT NULL,
				monitor_type TEXT NOT NULL DEFAULT 'ping',
				docker_host TEXT NOT NULL DEFAULT '',
				docker_container TEXT NOT NULL DEFAULT '',
				group_id BIGINT DEFAULT NULL REFERENCES ping_groups(id) ON DELETE SET NULL,
				interval_sec INTEGER NOT NULL DEFAULT 60,
				retries INTEGER NOT NULL DEFAULT 1,
				timeout_sec INTEGER NOT NULL DEFAULT 2,
				notify INTEGER NOT NULL DEFAULT 1,
				alert_cap INTEGER NOT NULL DEFAULT 1,
				enabled INTEGER NOT NULL DEFAULT 1,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_ping_monitors_group_id ON ping_monitors(group_id);`},
		{"ping_heartbeats", `
			CREATE TABLE IF NOT EXISTS ping_heartbeats (
				id BIGSERIAL PRIMARY KEY,
				monitor_id BIGINT NOT NULL REFERENCES ping_monitors(id) ON DELETE CASCADE,
				status INTEGER NOT NULL,
				latency_ms DOUBLE PRECISION,
				message TEXT,
				timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_ping_heartbeats_monitor_time ON ping_heartbeats(monitor_id, timestamp);`},
		{"ping_events", `
			CREATE TABLE IF NOT EXISTS ping_events (
				id BIGSERIAL PRIMARY KEY,
				monitor_id BIGINT NOT NULL REFERENCES ping_monitors(id) ON DELETE CASCADE,
				status INTEGER NOT NULL,
				message TEXT,
				timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_ping_events_monitor_time ON ping_events(monitor_id, timestamp);`},
		{"host_health_metrics", `
			CREATE TABLE IF NOT EXISTS host_health_metrics (
				id BIGSERIAL PRIMARY KEY,
				host_id BIGINT NOT NULL REFERENCES hosts(id) ON DELETE CASCADE,
				detected_template TEXT NOT NULL DEFAULT '',
				cpu_percent DOUBLE PRECISION,
				ram_percent DOUBLE PRECISION,
				ram_used_mb DOUBLE PRECISION,
				ram_total_mb DOUBLE PRECISION,
				temp_celsius DOUBLE PRECISION,
				ports_up INTEGER,
				ports_total INTEGER,
				uptime_seconds BIGINT,
				model TEXT NOT NULL DEFAULT '',
				timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_host_health_host_time ON host_health_metrics(host_id, timestamp);`},
		{"perf_targets", `
			CREATE TABLE IF NOT EXISTS perf_targets (
				id BIGSERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				target TEXT NOT NULL,
				probe_type TEXT NOT NULL DEFAULT 'icmp',
				color TEXT NOT NULL DEFAULT '#38bdf8',
				interval_sec INTEGER NOT NULL DEFAULT 60,
				packet_count INTEGER NOT NULL DEFAULT 4,
				timeout_sec INTEGER NOT NULL DEFAULT 2,
				notify INTEGER NOT NULL DEFAULT 1,
				alert_on_down INTEGER NOT NULL DEFAULT 1,
				latency_threshold_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
				loss_threshold_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
				jitter_threshold_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
				consecutive_breaches INTEGER NOT NULL DEFAULT 2,
				alert_cap INTEGER NOT NULL DEFAULT 1,
				enabled INTEGER NOT NULL DEFAULT 1,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);`},
		{"perf_samples", `
			CREATE TABLE IF NOT EXISTS perf_samples (
				id BIGSERIAL PRIMARY KEY,
				target_id BIGINT NOT NULL REFERENCES perf_targets(id) ON DELETE CASCADE,
				min_ms DOUBLE PRECISION,
				avg_ms DOUBLE PRECISION,
				max_ms DOUBLE PRECISION,
				jitter_ms DOUBLE PRECISION,
				packet_loss DOUBLE PRECISION NOT NULL DEFAULT 0,
				status_code INTEGER NOT NULL DEFAULT 0,
				success INTEGER NOT NULL DEFAULT 1,
				message TEXT NOT NULL DEFAULT '',
				timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_perf_samples_target_time ON perf_samples(target_id, timestamp);`},
		{"perf_events", `
			CREATE TABLE IF NOT EXISTS perf_events (
				id BIGSERIAL PRIMARY KEY,
				target_id BIGINT NOT NULL REFERENCES perf_targets(id) ON DELETE CASCADE,
				severity TEXT NOT NULL,
				avg_ms DOUBLE PRECISION,
				jitter_ms DOUBLE PRECISION,
				packet_loss DOUBLE PRECISION NOT NULL DEFAULT 0,
				message TEXT NOT NULL DEFAULT '',
				timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_perf_events_target_time ON perf_events(target_id, timestamp);`},
		{"speedtest_results", `
			CREATE TABLE IF NOT EXISTS speedtest_results (
				id BIGSERIAL PRIMARY KEY,
				server_id TEXT NOT NULL DEFAULT '',
				server_name TEXT NOT NULL DEFAULT '',
				sponsor TEXT NOT NULL DEFAULT '',
				city TEXT NOT NULL DEFAULT '',
				country TEXT NOT NULL DEFAULT '',
				country_code TEXT NOT NULL DEFAULT '',
				is_local INTEGER NOT NULL DEFAULT 0,
				ping_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
				jitter_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
				download_mbps DOUBLE PRECISION NOT NULL DEFAULT 0,
				upload_mbps DOUBLE PRECISION NOT NULL DEFAULT 0,
				bytes_downloaded BIGINT NOT NULL DEFAULT 0,
				bytes_uploaded BIGINT NOT NULL DEFAULT 0,
				timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_speedtest_results_time ON speedtest_results(timestamp);`},
		{"log_sources", `
			CREATE TABLE IF NOT EXISTS log_sources (
				id BIGSERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				vendor TEXT NOT NULL DEFAULT 'mikrotik',
				ingest_mode TEXT NOT NULL DEFAULT 'syslog',
				source_ip TEXT NOT NULL DEFAULT '',
				api_url TEXT NOT NULL DEFAULT '',
				api_site TEXT NOT NULL DEFAULT 'default',
				api_username TEXT NOT NULL DEFAULT '',
				api_password TEXT NOT NULL DEFAULT '',
				api_key TEXT NOT NULL DEFAULT '',
				tls_skip_verify INTEGER NOT NULL DEFAULT 1,
				poll_interval_sec INTEGER NOT NULL DEFAULT 60,
				enabled INTEGER NOT NULL DEFAULT 1,
				last_log_at TIMESTAMPTZ,
				last_poll_status TEXT NOT NULL DEFAULT '',
				last_poll_error TEXT NOT NULL DEFAULT '',
				logs_ingested BIGINT NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_log_sources_ip ON log_sources(source_ip);`},
		{"router_logs", `
			CREATE TABLE IF NOT EXISTS router_logs (
				id BIGSERIAL PRIMARY KEY,
				source_id BIGINT REFERENCES log_sources(id) ON DELETE SET NULL,
				source_name TEXT NOT NULL DEFAULT '',
				source_ip TEXT NOT NULL DEFAULT '',
				vendor TEXT NOT NULL DEFAULT 'generic',
				protocol_ingest TEXT NOT NULL DEFAULT 'syslog_udp',
				timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				severity TEXT NOT NULL DEFAULT 'info',
				category TEXT NOT NULL DEFAULT 'system',
				action TEXT NOT NULL DEFAULT '',
				src_ip TEXT NOT NULL DEFAULT '',
				src_port INTEGER NOT NULL DEFAULT 0,
				dst_ip TEXT NOT NULL DEFAULT '',
				dst_port INTEGER NOT NULL DEFAULT 0,
				net_proto TEXT NOT NULL DEFAULT '',
				mac_address TEXT NOT NULL DEFAULT '',
				username TEXT NOT NULL DEFAULT '',
				hostname TEXT NOT NULL DEFAULT '',
				app_name TEXT NOT NULL DEFAULT '',
				message TEXT NOT NULL DEFAULT '',
				raw_message TEXT NOT NULL DEFAULT '',
				extra_json JSONB NOT NULL DEFAULT '{}'::jsonb,
				external_id TEXT DEFAULT NULL
			);
			CREATE INDEX IF NOT EXISTS idx_router_logs_ts ON router_logs(timestamp DESC);
			CREATE INDEX IF NOT EXISTS idx_router_logs_source_ts ON router_logs(source_id, timestamp DESC);
			CREATE INDEX IF NOT EXISTS idx_router_logs_src_ip_ts ON router_logs(src_ip, timestamp DESC);
			CREATE INDEX IF NOT EXISTS idx_router_logs_dst_ip_ts ON router_logs(dst_ip, timestamp DESC);
			CREATE INDEX IF NOT EXISTS idx_router_logs_mac_ts ON router_logs(mac_address, timestamp DESC);
			CREATE INDEX IF NOT EXISTS idx_router_logs_severity_ts ON router_logs(severity, timestamp DESC);
			CREATE INDEX IF NOT EXISTS idx_router_logs_vendor_ts ON router_logs(vendor, timestamp DESC);
			CREATE UNIQUE INDEX IF NOT EXISTS idx_router_logs_external_id ON router_logs(source_id, external_id) WHERE external_id IS NOT NULL;
			CREATE INDEX IF NOT EXISTS idx_router_logs_fts ON router_logs USING GIN (
				to_tsvector('simple',
					coalesce(message, '') || ' ' ||
					coalesce(hostname, '') || ' ' ||
					coalesce(username, '') || ' ' ||
					coalesce(app_name, '') || ' ' ||
					coalesce(src_ip, '') || ' ' ||
					coalesce(dst_ip, '') || ' ' ||
					coalesce(mac_address, '')
				)
			);`},
	}

	for _, tbl := range stmts {
		if _, err := DB.Exec(tbl.sql); err != nil {
			log.Fatalf("Error creating %s table: %v", tbl.name, err)
		}
	}

	ensureAdditiveMigrations()
	log.Println("[DB] PostgreSQL schema initialized successfully with all tables.")
}

func ensureAdditiveMigrations() {
	alterStmts := []string{
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS snmp_version TEXT NOT NULL DEFAULT 'v2c'`,
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS snmp_port INTEGER NOT NULL DEFAULT 161`,
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS snmp_v3_security_level TEXT NOT NULL DEFAULT 'noAuthNoPriv'`,
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS snmp_v3_username TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS snmp_v3_auth_protocol TEXT NOT NULL DEFAULT 'SHA'`,
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS snmp_v3_auth_password TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS snmp_v3_priv_protocol TEXT NOT NULL DEFAULT 'AES'`,
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS snmp_v3_priv_password TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE hosts ADD COLUMN IF NOT EXISTS device_template TEXT NOT NULL DEFAULT 'auto'`,
		`ALTER TABLE ping_groups ADD COLUMN IF NOT EXISTS in_outage INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE ping_groups ADD COLUMN IF NOT EXISTS outage_since TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE ping_monitors ADD COLUMN IF NOT EXISTS monitor_type TEXT NOT NULL DEFAULT 'ping'`,
		`ALTER TABLE ping_monitors ADD COLUMN IF NOT EXISTS docker_host TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE ping_monitors ADD COLUMN IF NOT EXISTS docker_container TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE ping_monitors ADD COLUMN IF NOT EXISTS group_id BIGINT DEFAULT NULL`,
		`ALTER TABLE perf_targets ADD COLUMN IF NOT EXISTS notify INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE perf_targets ADD COLUMN IF NOT EXISTS alert_on_down INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE perf_targets ADD COLUMN IF NOT EXISTS latency_threshold_ms DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE perf_targets ADD COLUMN IF NOT EXISTS loss_threshold_pct DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE perf_targets ADD COLUMN IF NOT EXISTS jitter_threshold_ms DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE perf_targets ADD COLUMN IF NOT EXISTS consecutive_breaches INTEGER NOT NULL DEFAULT 2`,
		`ALTER TABLE alert_rules ADD COLUMN IF NOT EXISTS alert_cap INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE ping_monitors ADD COLUMN IF NOT EXISTS alert_cap INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE ping_groups ADD COLUMN IF NOT EXISTS alert_cap INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE ping_groups ADD COLUMN IF NOT EXISTS alerts_sent INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE perf_targets ADD COLUMN IF NOT EXISTS alert_cap INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_secret TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_pending_secret TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_enabled INTEGER NOT NULL DEFAULT 0`,
	}
	for _, stmt := range alterStmts {
		if _, err := DB.Exec(stmt); err != nil {
			log.Printf("[DB Migration] Warning executing %q: %v", stmt, err)
		}
	}

	// Upgrade legacy "v3:<username>" hosts into structured SNMP v3 fields
	res, err := DB.Exec(`
		UPDATE hosts
		SET snmp_version = 'v3',
		    snmp_v3_username = substring(community FROM 4),
		    snmp_v3_security_level = 'noAuthNoPriv',
		    community = ''
		WHERE snmp_version = 'v2c' AND community LIKE 'v3:%'
	`)
	if err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			log.Printf("[DB Migration] Migrated %d legacy v3: host(s) to structured SNMP v3 config", n)
		}
	}
}
