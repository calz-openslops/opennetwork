package housekeeper

import (
	"log"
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

// RunCleanup deletes old graph data from the metrics table
func RunCleanup() error {
	// 1. Fetch retention setting (default to 90 days if missing)
	var daysStr string
	err := db.DB.QueryRow("SELECT value FROM settings WHERE key = 'data_retention_days'").Scan(&daysStr)
	if err != nil {
		daysStr = "90" // Fallback safety net
	}

	// 2. Execute the database purge
	// SQLite syntax to delete records older than X days
	query := `DELETE FROM metrics WHERE timestamp < datetime('now', '-' || ? || ' days')`
	result, err := db.DB.Exec(query, daysStr)
	if err != nil {
		log.Printf("[Housekeeper Error] Failed to purge old metrics: %v", err)
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		log.Printf("[Housekeeper] 🧹 Successfully purged %d old graph data points.", rowsAffected)
	}

	// 3. Purge Device Monitor heartbeats with the same retention policy
	pingResult, err := db.DB.Exec(`DELETE FROM ping_heartbeats WHERE timestamp < strftime('%Y-%m-%d %H:%M:%S', 'now', '-' || ? || ' days')`, daysStr)
	if err != nil {
		log.Printf("[Housekeeper Error] Failed to purge old ping heartbeats: %v", err)
		return err
	}
	if n, _ := pingResult.RowsAffected(); n > 0 {
		log.Printf("[Housekeeper] 🧹 Purged %d old device heartbeats.", n)
	}

	// 4. Purge host health metrics with the same retention policy
	healthResult, err := db.DB.Exec(`DELETE FROM host_health_metrics WHERE timestamp < datetime('now', '-' || ? || ' days')`, daysStr)
	if err != nil {
		log.Printf("[Housekeeper Error] Failed to purge old host health metrics: %v", err)
		return err
	}
	if n, _ := healthResult.RowsAffected(); n > 0 {
		log.Printf("[Housekeeper] 🧹 Purged %d old host health snapshots.", n)
	}

	// 5. Purge Tool 3 ping performance samples & events with the same retention policy
	perfResult, err := db.DB.Exec(`DELETE FROM perf_samples WHERE timestamp < strftime('%Y-%m-%d %H:%M:%S', 'now', '-' || ? || ' days')`, daysStr)
	if err != nil {
		log.Printf("[Housekeeper Error] Failed to purge old ping performance samples: %v", err)
		return err
	}
	if n, _ := perfResult.RowsAffected(); n > 0 {
		log.Printf("[Housekeeper] 🧹 Purged %d old ping performance samples.", n)
	}
	_, _ = db.DB.Exec(`DELETE FROM perf_events WHERE timestamp < strftime('%Y-%m-%d %H:%M:%S', 'now', '-' || ? || ' days')`, daysStr)
	_, _ = db.DB.Exec(`DELETE FROM speedtest_results WHERE timestamp < strftime('%Y-%m-%d %H:%M:%S', 'now', '-' || ? || ' days')`, daysStr)

	return nil
}
