package housekeeper

import (
	"log"
	"strconv"
	"strings"
	"time"

	"opennetwork/internal/db"
)

// Start begins the daily background cleanup task
func Start() {
	log.Println("Initializing Background Housekeeper (Runs every 24h)...")

	// Run once immediately on startup, then tick every 24 hours
	go func() {
		for {
			RunCleanup()
			time.Sleep(24 * time.Hour)
		}
	}()
}

// RunCleanup deletes old time-series records according to the configured retention policy.
func RunCleanup() error {
	// 1. Fetch retention setting (default to 90 days if missing)
	var daysStr string
	err := db.DB.QueryRow("SELECT value FROM settings WHERE key = 'data_retention_days'").Scan(&daysStr)
	days := 90
	if err == nil {
		if parsed, perr := strconv.Atoi(strings.TrimSpace(daysStr)); perr == nil && parsed > 0 {
			days = parsed
		}
	}

	cutoff := time.Now().UTC().AddDate(0, 0, -days)

	// 2. Purge old SNMP bandwidth metrics
	result, err := db.DB.Exec(`DELETE FROM metrics WHERE timestamp < ?`, cutoff)
	if err != nil {
		log.Printf("[Housekeeper Error] Failed to purge old metrics: %v", err)
		return err
	}
	if n, _ := result.RowsAffected(); n > 0 {
		log.Printf("[Housekeeper] 🧹 Successfully purged %d old graph data points.", n)
	}

	// 3. Purge Device Monitor heartbeats
	pingResult, err := db.DB.Exec(`DELETE FROM ping_heartbeats WHERE timestamp < ?`, cutoff)
	if err != nil {
		log.Printf("[Housekeeper Error] Failed to purge old ping heartbeats: %v", err)
		return err
	}
	if n, _ := pingResult.RowsAffected(); n > 0 {
		log.Printf("[Housekeeper] 🧹 Purged %d old device heartbeats.", n)
	}

	// 4. Purge host health snapshots
	healthResult, err := db.DB.Exec(`DELETE FROM host_health_metrics WHERE timestamp < ?`, cutoff)
	if err != nil {
		log.Printf("[Housekeeper Error] Failed to purge old host health metrics: %v", err)
		return err
	}
	if n, _ := healthResult.RowsAffected(); n > 0 {
		log.Printf("[Housekeeper] 🧹 Purged %d old host health snapshots.", n)
	}

	// 5. Purge Tool 3 ping performance samples & events and Tool 4 speedtest results
	perfResult, err := db.DB.Exec(`DELETE FROM perf_samples WHERE timestamp < ?`, cutoff)
	if err != nil {
		log.Printf("[Housekeeper Error] Failed to purge old ping performance samples: %v", err)
		return err
	}
	if n, _ := perfResult.RowsAffected(); n > 0 {
		log.Printf("[Housekeeper] 🧹 Purged %d old ping performance samples.", n)
	}
	_, _ = db.DB.Exec(`DELETE FROM perf_events WHERE timestamp < ?`, cutoff)
	_, _ = db.DB.Exec(`DELETE FROM speedtest_results WHERE timestamp < ?`, cutoff)

	// 6. Purge Tool 5 router logs using dedicated log_retention_days (default 30 days)
	logDays := 30
	var logDaysStr string
	if lerr := db.DB.QueryRow("SELECT value FROM settings WHERE key = 'log_retention_days'").Scan(&logDaysStr); lerr == nil {
		if parsed, perr := strconv.Atoi(strings.TrimSpace(logDaysStr)); perr == nil && parsed > 0 {
			logDays = parsed
		}
	}
	logCutoff := time.Now().UTC().AddDate(0, 0, -logDays)
	if logRes, lerr := db.DB.Exec(`DELETE FROM router_logs WHERE timestamp < ?`, logCutoff); lerr == nil {
		if n, _ := logRes.RowsAffected(); n > 0 {
			log.Printf("[Housekeeper] 🧹 Purged %d old router logs (retention=%dd).", n, logDays)
		}
	}

	// 7. Clean expired auth sessions
	_, _ = db.DB.Exec(`DELETE FROM sessions WHERE expires_at < NOW()`)

	return nil
}
