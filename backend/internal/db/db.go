package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// InitDB initializes the SQLite database and creates tables
func InitDB(filepath string) {
	var err error
	// busy_timeout lets concurrent writers (SNMP poller + ping monitor) wait instead of failing with "database is locked"
	DB, err = sql.Open("sqlite3", filepath+"?_busy_timeout=5000")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Enable foreign keys in SQLite
	_, err = DB.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Fatalf("Failed to enable foreign keys: %v", err)
	}

	createTables()
}

func createTables() {
	// 1. Hosts Table
	hostsTable := `
	CREATE TABLE IF NOT EXISTS hosts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		ip TEXT NOT NULL UNIQUE,
		community TEXT NOT NULL DEFAULT '',
		enabled INTEGER DEFAULT 1,
		snmp_version TEXT NOT NULL DEFAULT 'v2c',
		snmp_port INTEGER NOT NULL DEFAULT 161,
		snmp_v3_security_level TEXT NOT NULL DEFAULT 'noAuthNoPriv',
		snmp_v3_username TEXT NOT NULL DEFAULT '',
		snmp_v3_auth_protocol TEXT NOT NULL DEFAULT 'SHA',
		snmp_v3_auth_password TEXT NOT NULL DEFAULT '',
		snmp_v3_priv_protocol TEXT NOT NULL DEFAULT 'AES',
		snmp_v3_priv_password TEXT NOT NULL DEFAULT '',
		device_template TEXT NOT NULL DEFAULT 'auto'
	);`

	// 2. Interfaces Table
	interfacesTable := `
	CREATE TABLE IF NOT EXISTS interfaces (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		host_id INTEGER,
		index_num INTEGER NOT NULL,
		name TEXT NOT NULL,
		monitoring INTEGER DEFAULT 0,
		FOREIGN KEY(host_id) REFERENCES hosts(id) ON DELETE CASCADE,
		UNIQUE(host_id, index_num)
	);`

	// 3. Metrics Table
	metricsTable := `
	CREATE TABLE IF NOT EXISTS metrics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		interface_id INTEGER,
		download_mbps REAL NOT NULL,
		upload_mbps REAL NOT NULL,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(interface_id) REFERENCES interfaces(id) ON DELETE CASCADE
	);`

	// 4. Settings Table (For Telegram & Uptime Kuma style configs)
	settingsTable := `
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT
	);`

	// 5. Alert Rules Table (NEW: Connects hosts to their specific traffic rules)
	alertRulesTable := `
	CREATE TABLE IF NOT EXISTS alert_rules (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		host_id INTEGER NOT NULL,
		port TEXT NOT NULL,
		direction TEXT NOT NULL, 
		alert_threshold_mbps INTEGER NOT NULL,
		alert_duration_mins INTEGER NOT NULL,
		alert_template TEXT,
		recovery_threshold_mbps INTEGER NOT NULL,
		recovery_duration_mins INTEGER NOT NULL,
		recovery_template TEXT,
		enabled INTEGER DEFAULT 1,
		FOREIGN KEY(host_id) REFERENCES hosts(id) ON DELETE CASCADE
	);`

	// 6. User Dashboards Table (NEW: Stores per-user widget layouts)
	userDashboardsTable := `
	CREATE TABLE IF NOT EXISTS user_dashboards (
		user_id INTEGER PRIMARY KEY,
		config_json TEXT,
		FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	// 7. Device Monitor (Tool 2): groups, ping & docker monitors, heartbeats and status-change events
	pingGroupsTable := `
	CREATE TABLE IF NOT EXISTS ping_groups (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '',
		color TEXT NOT NULL DEFAULT '#10b981',
		alert_mode TEXT NOT NULL DEFAULT 'individual',
		in_outage INTEGER NOT NULL DEFAULT 0,
		outage_since TEXT NOT NULL DEFAULT '',
		sort_order INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S', 'now'))
	);`

	pingMonitorsTable := `
	CREATE TABLE IF NOT EXISTS ping_monitors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		host TEXT NOT NULL,
		monitor_type TEXT NOT NULL DEFAULT 'ping',
		docker_host TEXT NOT NULL DEFAULT '',
		docker_container TEXT NOT NULL DEFAULT '',
		group_id INTEGER DEFAULT NULL,
		interval_sec INTEGER NOT NULL DEFAULT 60,
		retries INTEGER NOT NULL DEFAULT 1,
		timeout_sec INTEGER NOT NULL DEFAULT 2,
		notify INTEGER NOT NULL DEFAULT 1,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S', 'now')),
		FOREIGN KEY(group_id) REFERENCES ping_groups(id) ON DELETE SET NULL
	);`

	pingHeartbeatsTable := `
	CREATE TABLE IF NOT EXISTS ping_heartbeats (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		monitor_id INTEGER NOT NULL,
		status INTEGER NOT NULL,
		latency_ms REAL,
		message TEXT,
		timestamp TEXT NOT NULL,
		FOREIGN KEY(monitor_id) REFERENCES ping_monitors(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_ping_heartbeats_monitor_time ON ping_heartbeats(monitor_id, timestamp);`

	pingEventsTable := `
	CREATE TABLE IF NOT EXISTS ping_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		monitor_id INTEGER NOT NULL,
		status INTEGER NOT NULL,
		message TEXT,
		timestamp TEXT NOT NULL,
		FOREIGN KEY(monitor_id) REFERENCES ping_monitors(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_ping_events_monitor_time ON ping_events(monitor_id, timestamp);`

	// 8. Host Health Metrics Table (Tool 1 Phase 2: CPU, RAM, Temp, Used Ports, Uptime)
	hostHealthTable := `
	CREATE TABLE IF NOT EXISTS host_health_metrics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		host_id INTEGER NOT NULL,
		detected_template TEXT NOT NULL DEFAULT '',
		cpu_percent REAL,
		ram_percent REAL,
		ram_used_mb REAL,
		ram_total_mb REAL,
		temp_celsius REAL,
		ports_up INTEGER,
		ports_total INTEGER,
		uptime_seconds INTEGER,
		model TEXT NOT NULL DEFAULT '',
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(host_id) REFERENCES hosts(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_host_health_host_time ON host_health_metrics(host_id, timestamp);`

	// 9. Ping Performance Monitor (Tool 3): DNS/URL/server latency & packet loss analytics
	perfTargetsTable := `
	CREATE TABLE IF NOT EXISTS perf_targets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		target TEXT NOT NULL,
		probe_type TEXT NOT NULL DEFAULT 'icmp',
		color TEXT NOT NULL DEFAULT '#38bdf8',
		interval_sec INTEGER NOT NULL DEFAULT 60,
		packet_count INTEGER NOT NULL DEFAULT 4,
		timeout_sec INTEGER NOT NULL DEFAULT 2,
		notify INTEGER NOT NULL DEFAULT 1,
		alert_on_down INTEGER NOT NULL DEFAULT 1,
		latency_threshold_ms REAL NOT NULL DEFAULT 0,
		loss_threshold_pct REAL NOT NULL DEFAULT 0,
		jitter_threshold_ms REAL NOT NULL DEFAULT 0,
		consecutive_breaches INTEGER NOT NULL DEFAULT 2,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S', 'now'))
	);`

	perfSamplesTable := `
	CREATE TABLE IF NOT EXISTS perf_samples (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		target_id INTEGER NOT NULL,
		min_ms REAL,
		avg_ms REAL,
		max_ms REAL,
		jitter_ms REAL,
		packet_loss REAL NOT NULL DEFAULT 0,
		status_code INTEGER NOT NULL DEFAULT 0,
		success INTEGER NOT NULL DEFAULT 1,
		message TEXT NOT NULL DEFAULT '',
		timestamp TEXT NOT NULL,
		FOREIGN KEY(target_id) REFERENCES perf_targets(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_perf_samples_target_time ON perf_samples(target_id, timestamp);`

	perfEventsTable := `
	CREATE TABLE IF NOT EXISTS perf_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		target_id INTEGER NOT NULL,
		severity TEXT NOT NULL,
		avg_ms REAL,
		jitter_ms REAL,
		packet_loss REAL NOT NULL DEFAULT 0,
		message TEXT NOT NULL DEFAULT '',
		timestamp TEXT NOT NULL,
		FOREIGN KEY(target_id) REFERENCES perf_targets(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_perf_events_target_time ON perf_events(target_id, timestamp);`

	// 10. Speed Test (Tool 4): Local & Global bandwidth test history
	speedtestResultsTable := `
	CREATE TABLE IF NOT EXISTS speedtest_results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		server_id TEXT NOT NULL DEFAULT '',
		server_name TEXT NOT NULL DEFAULT '',
		sponsor TEXT NOT NULL DEFAULT '',
		city TEXT NOT NULL DEFAULT '',
		country TEXT NOT NULL DEFAULT '',
		country_code TEXT NOT NULL DEFAULT '',
		is_local INTEGER NOT NULL DEFAULT 0,
		ping_ms REAL NOT NULL DEFAULT 0,
		jitter_ms REAL NOT NULL DEFAULT 0,
		download_mbps REAL NOT NULL DEFAULT 0,
		upload_mbps REAL NOT NULL DEFAULT 0,
		bytes_downloaded INTEGER NOT NULL DEFAULT 0,
		bytes_uploaded INTEGER NOT NULL DEFAULT 0,
		timestamp TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_speedtest_results_time ON speedtest_results(timestamp);`

	for _, tbl := range []struct {
		name string
		stmt string
	}{
		{"ping_groups", pingGroupsTable},
		{"ping_monitors", pingMonitorsTable},
		{"ping_heartbeats", pingHeartbeatsTable},
		{"ping_events", pingEventsTable},
		{"host_health_metrics", hostHealthTable},
		{"perf_targets", perfTargetsTable},
		{"perf_samples", perfSamplesTable},
		{"perf_events", perfEventsTable},
		{"speedtest_results", speedtestResultsTable},
	} {
		if _, err := DB.Exec(tbl.stmt); err != nil {
			log.Fatalf("Error creating %s table: %v", tbl.name, err)
		}
	}

	// Execute tables creation
	_, err := DB.Exec(hostsTable)
	if err != nil {
		log.Fatalf("Error creating hosts table: %v", err)
	}

	_, err = DB.Exec(interfacesTable)
	if err != nil {
		log.Fatalf("Error creating interfaces table: %v", err)
	}

	_, err = DB.Exec(metricsTable)
	if err != nil {
		log.Fatalf("Error creating metrics table: %v", err)
	}

	_, err = DB.Exec(settingsTable)
	if err != nil {
		log.Fatalf("Error creating settings table: %v", err)
	}

	// Run our new alert rules table execution block
	_, err = DB.Exec(alertRulesTable)
	if err != nil {
		log.Fatalf("Error creating alert_rules table: %v", err)
	}

	// Execute table creation
	_, err = DB.Exec(userDashboardsTable)
	if err != nil {
		log.Fatalf("Error creating user_dashboards table: %v", err)
	}

	migrateHostsSNMPColumns()
	migratePingGroupsColumns()
	migratePingMonitorsColumns()
	migratePerfTargetsColumns()

	log.Println("Database initialized successfully with all tables.")
}

// migratePingGroupsColumns adds persisted outage state columns to existing ping_groups tables.
func migratePingGroupsColumns() {
	existing := map[string]bool{}
	rows, err := DB.Query(`PRAGMA table_info(ping_groups)`)
	if err != nil {
		log.Printf("[DB Migration] Failed inspecting ping_groups columns: %v", err)
		return
	}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt interface{}
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			existing[name] = true
		}
	}
	rows.Close()

	migrations := []struct {
		col  string
		stmt string
	}{
		{"in_outage", `ALTER TABLE ping_groups ADD COLUMN in_outage INTEGER NOT NULL DEFAULT 0`},
		{"outage_since", `ALTER TABLE ping_groups ADD COLUMN outage_since TEXT NOT NULL DEFAULT ''`},
	}

	for _, m := range migrations {
		if existing[m.col] {
			continue
		}
		if _, err := DB.Exec(m.stmt); err != nil {
			log.Fatalf("Failed migrating ping_groups.%s: %v", m.col, err)
		}
		log.Printf("[DB Migration] Added column ping_groups.%s", m.col)
	}
}

// migratePerfTargetsColumns adds performance alerting columns to existing perf_targets tables.
func migratePerfTargetsColumns() {
	existing := map[string]bool{}
	rows, err := DB.Query(`PRAGMA table_info(perf_targets)`)
	if err != nil {
		log.Printf("[DB Migration] Failed inspecting perf_targets columns: %v", err)
		return
	}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt interface{}
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			existing[name] = true
		}
	}
	rows.Close()

	migrations := []struct {
		col  string
		stmt string
	}{
		{"notify", `ALTER TABLE perf_targets ADD COLUMN notify INTEGER NOT NULL DEFAULT 1`},
		{"alert_on_down", `ALTER TABLE perf_targets ADD COLUMN alert_on_down INTEGER NOT NULL DEFAULT 1`},
		{"latency_threshold_ms", `ALTER TABLE perf_targets ADD COLUMN latency_threshold_ms REAL NOT NULL DEFAULT 0`},
		{"loss_threshold_pct", `ALTER TABLE perf_targets ADD COLUMN loss_threshold_pct REAL NOT NULL DEFAULT 0`},
		{"jitter_threshold_ms", `ALTER TABLE perf_targets ADD COLUMN jitter_threshold_ms REAL NOT NULL DEFAULT 0`},
		{"consecutive_breaches", `ALTER TABLE perf_targets ADD COLUMN consecutive_breaches INTEGER NOT NULL DEFAULT 2`},
	}

	for _, m := range migrations {
		if existing[m.col] {
			continue
		}
		if _, err := DB.Exec(m.stmt); err != nil {
			log.Fatalf("Failed migrating perf_targets.%s: %v", m.col, err)
		}
		log.Printf("[DB Migration] Added column perf_targets.%s", m.col)
	}
}

// migratePingMonitorsColumns adds Docker container monitoring columns to existing ping_monitors tables.
func migratePingMonitorsColumns() {
	existing := map[string]bool{}
	rows, err := DB.Query(`PRAGMA table_info(ping_monitors)`)
	if err != nil {
		log.Printf("[DB Migration] Failed inspecting ping_monitors columns: %v", err)
		return
	}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt interface{}
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			existing[name] = true
		}
	}
	rows.Close()

	migrations := []struct {
		col  string
		stmt string
	}{
		{"monitor_type", `ALTER TABLE ping_monitors ADD COLUMN monitor_type TEXT NOT NULL DEFAULT 'ping'`},
		{"docker_host", `ALTER TABLE ping_monitors ADD COLUMN docker_host TEXT NOT NULL DEFAULT ''`},
		{"docker_container", `ALTER TABLE ping_monitors ADD COLUMN docker_container TEXT NOT NULL DEFAULT ''`},
		{"group_id", `ALTER TABLE ping_monitors ADD COLUMN group_id INTEGER DEFAULT NULL`},
	}

	for _, m := range migrations {
		if existing[m.col] {
			continue
		}
		if _, err := DB.Exec(m.stmt); err != nil {
			log.Fatalf("Failed migrating ping_monitors.%s: %v", m.col, err)
		}
		log.Printf("[DB Migration] Added column ping_monitors.%s", m.col)
	}
}

// migrateHostsSNMPColumns adds SNMP v2c/v3 columns to existing databases and
// upgrades any legacy "v3:<username>" community entries automatically.
func migrateHostsSNMPColumns() {
	existing := map[string]bool{}
	rows, err := DB.Query(`PRAGMA table_info(hosts)`)
	if err != nil {
		log.Printf("[DB Migration] Failed inspecting hosts columns: %v", err)
		return
	}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt interface{}
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			existing[name] = true
		}
	}
	rows.Close()

	migrations := []struct {
		col  string
		stmt string
	}{
		{"snmp_version", `ALTER TABLE hosts ADD COLUMN snmp_version TEXT NOT NULL DEFAULT 'v2c'`},
		{"snmp_port", `ALTER TABLE hosts ADD COLUMN snmp_port INTEGER NOT NULL DEFAULT 161`},
		{"snmp_v3_security_level", `ALTER TABLE hosts ADD COLUMN snmp_v3_security_level TEXT NOT NULL DEFAULT 'noAuthNoPriv'`},
		{"snmp_v3_username", `ALTER TABLE hosts ADD COLUMN snmp_v3_username TEXT NOT NULL DEFAULT ''`},
		{"snmp_v3_auth_protocol", `ALTER TABLE hosts ADD COLUMN snmp_v3_auth_protocol TEXT NOT NULL DEFAULT 'SHA'`},
		{"snmp_v3_auth_password", `ALTER TABLE hosts ADD COLUMN snmp_v3_auth_password TEXT NOT NULL DEFAULT ''`},
		{"snmp_v3_priv_protocol", `ALTER TABLE hosts ADD COLUMN snmp_v3_priv_protocol TEXT NOT NULL DEFAULT 'AES'`},
		{"snmp_v3_priv_password", `ALTER TABLE hosts ADD COLUMN snmp_v3_priv_password TEXT NOT NULL DEFAULT ''`},
		{"device_template", `ALTER TABLE hosts ADD COLUMN device_template TEXT NOT NULL DEFAULT 'auto'`},
	}

	for _, m := range migrations {
		if existing[m.col] {
			continue
		}
		if _, err := DB.Exec(m.stmt); err != nil {
			log.Fatalf("Failed migrating hosts.%s: %v", m.col, err)
		}
		log.Printf("[DB Migration] Added column hosts.%s", m.col)
	}

	// Upgrade legacy "v3:<username>" hosts into structured SNMP v3 fields
	res, err := DB.Exec(`
		UPDATE hosts
		SET snmp_version = 'v3',
		    snmp_v3_username = substr(community, 4),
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
