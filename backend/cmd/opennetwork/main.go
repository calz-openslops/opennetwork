package main

import (
	"database/sql"
	"fmt"
	"log"
	"opennetwork/internal/api"
	"opennetwork/internal/db"
	"opennetwork/internal/housekeeper"
	"opennetwork/internal/logcollector"
	"opennetwork/internal/models"
	"opennetwork/internal/perfmon"
	"opennetwork/internal/pingmon"
	"opennetwork/internal/poller"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// 1. Initialize PostgreSQL & Redis connections
	db.InitFromEnv()
	defer db.Close()

	// 2. Automatically Seed Default Admin User if empty
	ensureAuthSystem()

	fmt.Printf("\nInitialization successful! opennetwork ready (%s).\n", db.HealthSummary())
	fmt.Println("-------------------------------------------------------------------")

	// 3. START THE BACKGROUND POLLING ENGINE
	poller.Start(60 * time.Second)

	// 3b. START THE DEVICE MONITOR (Tool 2: ping up/down alerts)
	pingmon.Start()

	// 3c. START THE PING PERFORMANCE MONITOR (Tool 3: DNS/URL latency analytics)
	perfmon.Start()

	// 3d. START THE ROUTER LOG COLLECTOR (Tool 5: Syslog UDP/TCP + UniFi API)
	logcollector.Start()

	// 4. START THE BACKGROUND HOUSEKEEPER (Janitor)
	housekeeper.Start()

	// 5. START THE WEB API SERVER (port can be overridden with OPENNETWORK_PORT)
	port := os.Getenv("OPENNETWORK_PORT")
	if port == "" {
		port = "8014"
	}
	fmt.Printf("Starting opennetwork API Server on http://localhost:%s...\n", port)
	router := api.SetupRouter()
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}
}

// ensureAuthSystem seeds the default admin account when no users exist yet.
func ensureAuthSystem() {
	// Check if any administrator accounts exist
	var count int
	err := db.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		log.Fatalf("Failed checking database user state: %v", err)
	}

	// Seed the default system account if completely empty
	if count == 0 {
		defaultPassword := "opennetwork" // default password for first-time setup (should be changed immediately after login)
		hashed, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("Failed hashing default administration credential: %v", err)
		}

		_, err = db.DB.Exec("INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)", "admin", string(hashed), "admin")
		if err != nil {
			log.Fatalf("Failed seeding default administrator: %v", err)
		}
		fmt.Println("\n🔒 [SECURITY]: No users detected. Generated default credentials:")
		fmt.Println("👉 Username: admin")
		fmt.Println("👉 Password: opennetwork")
	}
}

// ==============================================================================
// KEEP THESE FUNCTIONS DOWN HERE FOR NOW!
// ==============================================================================

func syncHostInDB(host models.Host) (int64, error) {
	var id int64
	err := db.DB.QueryRow("SELECT id FROM hosts WHERE ip = ?", host.IP).Scan(&id)

	if err == sql.ErrNoRows {
		err = db.DB.QueryRow(
			"INSERT INTO hosts (name, ip, community, enabled) VALUES (?, ?, ?, ?) RETURNING id",
			host.Name, host.IP, host.Community, 1,
		).Scan(&id)
		if err != nil {
			return 0, err
		}
		fmt.Printf("Added new host to database: %s (ID: %d)\n", host.Name, id)
	} else if err != nil {
		return 0, err
	} else {
		fmt.Printf("Host %s already exists in database (ID: %d)\n", host.Name, id)
	}

	return id, nil
}
