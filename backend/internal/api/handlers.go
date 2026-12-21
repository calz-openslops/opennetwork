package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"opennetwork/internal/db"
	"opennetwork/internal/models"
	"opennetwork/internal/poller"
	"opennetwork/internal/snmpclient"
	"opennetwork/internal/snmptemplate"
	"strconv"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gosnmp/gosnmp"
	"golang.org/x/crypto/bcrypt"
)

// SetupRouter initializes the Gin web server and defines our endpoints
func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", "X-Window-Start", "X-Window-End", "X-Bucket-Seconds"},
		AllowCredentials: false,
	}))

	// --- PUBLIC ENDPOINTS ---
	apiGroup := r.Group("/api")
	{
		apiGroup.POST("/auth/login", LoginHandler)
		apiGroup.GET("/auth/check", CheckAuthHandler)
		// Tool 5 SSE live tail validates Bearer header or ?token= query param internally
		apiGroup.GET("/logs/stream", StreamRouterLogs)
	}

	// --- SECURE PROTECTED ENDPOINTS ---
	protected := r.Group("/api")
	protected.Use(AuthMiddleware())
	{
		protected.GET("/interfaces", getInterfaces)
		protected.PUT("/interfaces/:id", updateInterface)
		protected.GET("/metrics/:id", getMetrics)

		// Host Management Routes
		protected.GET("/templates", GetDeviceTemplates)
		protected.GET("/hosts", getHosts)
		protected.POST("/hosts", saveHost)
		protected.POST("/hosts/test", testHostConnection)
		protected.GET("/hosts/health", GetHostsHealth)
		protected.GET("/hosts/:id/health", GetHostHealthHistory)
		protected.POST("/hosts/:id/poll-health", PollHostHealthNow)
		protected.POST("/hosts/:id/discover", discoverHostInterfaces)
		protected.DELETE("/hosts/:id", DeleteHost)

		// Alert Engine Routes (Assuming defined in alerts.go)
		protected.GET("/alerts", GetAlertRules)
		protected.POST("/alerts", SaveAlertRules)

		// Telegram Notification Routes (Assuming defined in telegram.go)
		protected.GET("/settings/telegram", GetTelegramSettings)
		protected.POST("/settings/telegram", SaveTelegramSettings)
		protected.POST("/settings/telegram/test", TestTelegramConnection)

		// Mattermost Notification Routes
		protected.GET("/settings/mattermost", GetMattermostSettings)
		protected.POST("/settings/mattermost", SaveMattermostSettings)
		protected.POST("/settings/mattermost/test", TestMattermostConnection)

		// Database & History Routes
		protected.GET("/settings/database", GetDatabaseStats)
		protected.POST("/settings/database", SaveDatabaseSettings)
		protected.POST("/settings/database/purge", PurgeMetrics)

		// NEW: User Management Routes
		protected.GET("/users", GetUsers)
		protected.POST("/users", CreateUser)
		protected.PUT("/users/:id", UpdateUser)
		protected.DELETE("/users/:id", DeleteUser)

		// NEW: Dashboard Configuration Routes
		protected.GET("/dashboard", GetDashboardConfig)
		protected.PUT("/dashboard", SaveDashboardConfig)

		// Tool 2: Device Monitor (groups, ping & docker containers)
		protected.GET("/pingmon/groups", GetPingGroups)
		protected.POST("/pingmon/groups", SavePingGroup)
		protected.DELETE("/pingmon/groups/:id", DeletePingGroup)
		protected.POST("/pingmon/groups/:id/action", GroupBulkAction)
		protected.GET("/pingmon/monitors", GetPingMonitors)
		protected.POST("/pingmon/monitors", SavePingMonitor)
		protected.GET("/pingmon/monitors/:id", GetPingMonitor)
		protected.DELETE("/pingmon/monitors/:id", DeletePingMonitor)
		protected.GET("/pingmon/monitors/:id/heartbeats", GetPingHeartbeats)
		protected.POST("/pingmon/monitors/:id/toggle", TogglePingMonitor)
		protected.POST("/pingmon/test", TestPing)
		protected.POST("/pingmon/docker/containers", ListDockerContainersHandler)
		protected.POST("/pingmon/docker/test", TestDockerContainerHandler)

		// Tool 3: Ping Performance Monitor (DNS / URL / Server latency analytics)
		protected.GET("/perfmon/targets", GetPerfTargets)
		protected.POST("/perfmon/targets", SavePerfTarget)
		protected.DELETE("/perfmon/targets/:id", DeletePerfTarget)
		protected.POST("/perfmon/targets/:id/toggle", TogglePerfTarget)
		protected.POST("/perfmon/test", TestPerfProbe)
		protected.GET("/perfmon/targets/:id/metrics", GetPerfMetrics)
		protected.GET("/perfmon/compare", ComparePerfTargets)
		protected.GET("/perfmon/events", GetPerfEvents)

		// Tool 4: Speed Test (Local & Global bandwidth test)
		protected.GET("/speedtest/config", GetSpeedtestConfig)
		protected.POST("/speedtest/config", SaveSpeedtestConfig)
		protected.GET("/speedtest/servers", GetSpeedtestServers)
		protected.POST("/speedtest/ping-servers", PingSpeedtestServers)
		protected.POST("/speedtest/run", RunSpeedtest)
		protected.GET("/speedtest/status/:jobId", GetSpeedtestStatus)
		protected.POST("/speedtest/cancel/:jobId", CancelSpeedtest)
		protected.GET("/speedtest/history", GetSpeedtestHistory)
		protected.DELETE("/speedtest/history/:id", DeleteSpeedtestHistoryItem)
		protected.DELETE("/speedtest/history", ClearSpeedtestHistory)

		// Tool 5: Router Log Record (MikroTik, FortiGate, UniFi OS & Local Docker Controller)
		protected.GET("/logs/status", GetLogsStatus)
		protected.GET("/logs/config", GetLogsConfig)
		protected.POST("/logs/config", SaveLogsConfig)
		protected.GET("/logs/sources", GetLogSources)
		protected.POST("/logs/sources", SaveLogSource)
		protected.DELETE("/logs/sources/:id", DeleteLogSource)
		protected.POST("/logs/sources/:id/toggle", ToggleLogSource)
		protected.POST("/logs/sources/:id/poll", PollLogSourceNow)
		protected.POST("/logs/sources/test-unifi", TestUniFiLogSource)
		protected.POST("/logs/ingest/test", IngestTestRouterLog)
		protected.POST("/logs/purge", PurgeRouterLogs)
		protected.GET("/logs/search", SearchRouterLogs)
		protected.GET("/logs/export", ExportRouterLogsCSV)

	}

	// -------------------------------------------------------------
	// SERVE EMBEDDED FRONTEND STATIC FILES
	// -------------------------------------------------------------
	// Serve the compiled static assets directory (js, css, images)
	r.Static("/assets", "./dist/assets")
	r.StaticFile("/favicon.png", "./dist/favicon.png")
	r.StaticFile("/apple-touch-icon.png", "./dist/apple-touch-icon.png")

	// Catch-all route: If the user refreshes on any frontend page, send them index.html
	r.NoRoute(func(c *gin.Context) {
		c.File("./dist/index.html")
	})

	return r
}

// ==============================================================================
// USER SECURITY & AUTHENTICATION ENGINES
// ==============================================================================

// AuthMiddleware intercepts API calls to ensure a valid session exists and extracts roles
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Access Denied: Missing auth credentials"})
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		// Fast path: check Redis session cache first
		if cached, ok := db.GetCachedSession(token); ok {
			c.Set("userID", cached.UserID)
			c.Set("role", cached.Role)
			c.Set("username", cached.Username)
			c.Next()
			return
		}

		var userID int
		var role, username string

		// Extract the user's role and username directly from their active session
		err := db.DB.QueryRow(`
			SELECT s.user_id, u.role, u.username FROM sessions s
			JOIN users u ON s.user_id = u.id
			WHERE s.token = ? AND s.expires_at > NOW()`, token).Scan(&userID, &role, &username)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Access Denied: Session expired or invalid"})
			return
		}

		db.CacheSession(token, db.CachedSession{
			UserID:   userID,
			Username: username,
			Role:     role,
		}, 2*time.Minute)

		// Inject security context into the request for downstream RBAC checks
		c.Set("userID", userID)
		c.Set("role", role)
		c.Set("username", username)
		c.Next()
	}
}

// LoginHandler processes user logins, updates hash checks, and generates session keys
func LoginHandler(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username and password required"})
		return
	}

	var userID int
	var passwordHash string
	var role string

	err := db.DB.QueryRow("SELECT id, password_hash, role FROM users WHERE username = ?", req.Username).Scan(&userID, &passwordHash, &role)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// Evaluate cryptographic hash matches
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// Generate secure session identifier string
	randBytes := make([]byte, 24)
	rand.Read(randBytes)
	token := hex.EncodeToString(randBytes)

	// Set session life (e.g., 7 Days session permanence)
	expiration := time.Now().UTC().Add(7 * 24 * time.Hour)

	_, err = db.DB.Exec("INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)", token, userID, expiration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed creating an active session mapping"})
		return
	}

	db.CacheSession(token, db.CachedSession{
		UserID:   userID,
		Username: req.Username,
		Role:     role,
	}, 2*time.Minute)

	c.JSON(http.StatusOK, gin.H{
		"token":    token,
		"username": req.Username,
		"role":     role,
	})
}

// CheckAuthHandler allows web client dashboards to verify token safety on page boots
func CheckAuthHandler(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		c.JSON(http.StatusUnauthorized, gin.H{"authenticated": false})
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")

	if cached, ok := db.GetCachedSession(token); ok {
		c.JSON(http.StatusOK, gin.H{"authenticated": true, "username": cached.Username, "role": cached.Role})
		return
	}

	var userID int
	var username, role string
	err := db.DB.QueryRow(`
		SELECT u.id, u.username, u.role FROM users u
		JOIN sessions s ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > NOW()`, token).Scan(&userID, &username, &role)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"authenticated": false})
		return
	}

	db.CacheSession(token, db.CachedSession{
		UserID:   userID,
		Username: username,
		Role:     role,
	}, 2*time.Minute)

	c.JSON(http.StatusOK, gin.H{"authenticated": true, "username": username, "role": role})
}

// ==============================================================================
// USER MANAGEMENT ENDPOINTS
// ==============================================================================

func GetUsers(c *gin.Context) {
	rows, err := db.DB.Query("SELECT id, username, role FROM users")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var id int
		var username, role string
		if err := rows.Scan(&id, &username, &role); err == nil {
			users = append(users, map[string]interface{}{
				"id":       id,
				"username": username,
				"role":     role,
			})
		}
	}

	if users == nil {
		users = []map[string]interface{}{}
	}

	c.JSON(http.StatusOK, users)
}

func CreateUser(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Guests cannot create users"})
		return
	}

	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Role     string `json:"role" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to secure password"})
		return
	}

	_, err = db.DB.Exec("INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)", req.Username, string(hashed), req.Role)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User created successfully"})
}

func invalidateUserSessionCache(userID int64) {
	rows, err := db.DB.Query("SELECT token FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		return
	}
	defer rows.Close()
	var tokens []string
	for rows.Next() {
		var t string
		if rows.Scan(&t) == nil {
			tokens = append(tokens, t)
		}
	}
	db.InvalidateSessionTokens(tokens)
}

func UpdateUser(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Guests cannot modify users"})
		return
	}

	targetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	callerUsername := c.GetString("username")

	// SUDO PROTECTION: If trying to modify ID 1 (admin), the caller must be admin
	if targetID == 1 && callerUsername != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only the Sudo Administrator can modify this account"})
		return
	}

	var req struct {
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	if req.Password != "" {
		hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		_, _ = db.DB.Exec("UPDATE users SET password_hash = ? WHERE id = ?", string(hashed), targetID)
	}

	// Sudo role cannot be downgraded
	if req.Role != "" && targetID != 1 {
		_, _ = db.DB.Exec("UPDATE users SET role = ? WHERE id = ?", req.Role, targetID)
	}
	invalidateUserSessionCache(targetID)

	c.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
}

func DeleteUser(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Guests cannot delete users"})
		return
	}

	targetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// SUDO PROTECTION: ID 1 can NEVER be deleted
	if targetID == 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "The Sudo Administrator account cannot be deleted"})
		return
	}

	// Prevent user from deleting themselves
	if int64(c.GetInt("userID")) == targetID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You cannot delete your own active session"})
		return
	}

	invalidateUserSessionCache(targetID)
	_, _ = db.DB.Exec("DELETE FROM users WHERE id = ?", targetID)
	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

// ==============================================================================
// CORE OPENNETWORK HANDLERS
// ==============================================================================

func getHosts(c *gin.Context) {
	rows, err := db.DB.Query(`
		SELECT id, name, ip, community, enabled,
		       snmp_version, snmp_port,
		       snmp_v3_security_level, snmp_v3_username,
		       snmp_v3_auth_protocol, snmp_v3_auth_password,
		       snmp_v3_priv_protocol, snmp_v3_priv_password,
		       device_template
		FROM hosts
		ORDER BY id ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch hosts from database"})
		return
	}
	defer rows.Close()

	var hosts []models.Host

	for rows.Next() {
		var h models.Host
		var enabledInt int
		if err := rows.Scan(
			&h.ID, &h.Name, &h.IP, &h.Community, &enabledInt,
			&h.SNMPVersion, &h.SNMPPort,
			&h.SNMPV3SecurityLevel, &h.SNMPV3Username,
			&h.SNMPV3AuthProtocol, &h.SNMPV3AuthPassword,
			&h.SNMPV3PrivProtocol, &h.SNMPV3PrivPassword,
			&h.DeviceTemplate,
		); err != nil {
			continue
		}
		h.Enabled = enabledInt == 1
		hosts = append(hosts, h)
	}

	if hosts == nil {
		hosts = []models.Host{}
	}

	c.JSON(http.StatusOK, hosts)
}

type hostPayload struct {
	ID                  int64  `json:"id"`
	Name                string `json:"name"`
	IP                  string `json:"ip"`
	Community           string `json:"community"`
	Enabled             bool   `json:"enabled"`
	SNMPVersion         string `json:"snmp_version"`
	SNMPPort            int    `json:"snmp_port"`
	SNMPV3SecurityLevel string `json:"snmp_v3_security_level"`
	SNMPV3Username      string `json:"snmp_v3_username"`
	SNMPV3AuthProtocol  string `json:"snmp_v3_auth_protocol"`
	SNMPV3AuthPassword  string `json:"snmp_v3_auth_password"`
	SNMPV3PrivProtocol  string `json:"snmp_v3_priv_protocol"`
	SNMPV3PrivPassword  string `json:"snmp_v3_priv_password"`
	DeviceTemplate      string `json:"device_template"`
}

func (p hostPayload) toSNMPConfig() snmpclient.Config {
	cfg := snmpclient.Config{
		IP:              p.IP,
		Port:            p.SNMPPort,
		Version:         p.SNMPVersion,
		Community:       p.Community,
		V3SecurityLevel: p.SNMPV3SecurityLevel,
		V3Username:      p.SNMPV3Username,
		V3AuthProtocol:  p.SNMPV3AuthProtocol,
		V3AuthPassword:  p.SNMPV3AuthPassword,
		V3PrivProtocol:  p.SNMPV3PrivProtocol,
		V3PrivPassword:  p.SNMPV3PrivPassword,
	}
	cfg.Normalize()
	return cfg
}

func saveHost(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}

	var req hostPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Device name is required"})
		return
	}

	cfg := req.toSNMPConfig()
	if err := cfg.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Clear fields that do not apply to the chosen version/security level
	if cfg.Version == "v2c" {
		cfg.V3Username = ""
		cfg.V3AuthPassword = ""
		cfg.V3PrivPassword = ""
	} else {
		cfg.Community = ""
		if cfg.V3SecurityLevel == "noAuthNoPriv" {
			cfg.V3AuthPassword = ""
			cfg.V3PrivPassword = ""
		} else if cfg.V3SecurityLevel == "authNoPriv" {
			cfg.V3PrivPassword = ""
		}
	}

	enabledInt := 0
	if req.Enabled {
		enabledInt = 1
	}

	deviceTemplate := snmptemplate.NormalizeTemplate(req.DeviceTemplate)

	var hostID int64

	// If ID > 0, it's an UPDATE. Otherwise, it's a NEW host.
	if req.ID > 0 {
		_, err := db.DB.Exec(`
			UPDATE hosts
			SET name=?, ip=?, community=?, enabled=?,
			    snmp_version=?, snmp_port=?,
			    snmp_v3_security_level=?, snmp_v3_username=?,
			    snmp_v3_auth_protocol=?, snmp_v3_auth_password=?,
			    snmp_v3_priv_protocol=?, snmp_v3_priv_password=?,
			    device_template=?
			WHERE id=?`,
			req.Name, cfg.IP, cfg.Community, enabledInt,
			cfg.Version, cfg.Port,
			cfg.V3SecurityLevel, cfg.V3Username,
			cfg.V3AuthProtocol, cfg.V3AuthPassword,
			cfg.V3PrivProtocol, cfg.V3PrivPassword,
			deviceTemplate,
			req.ID)
		if err != nil {
			if db.IsUniqueViolation(err) {
				c.JSON(http.StatusConflict, gin.H{"error": "Another host already uses this IP address"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update host configuration"})
			return
		}
		hostID = req.ID
	} else {
		err := db.DB.QueryRow(`
			INSERT INTO hosts (
				name, ip, community, enabled,
				snmp_version, snmp_port,
				snmp_v3_security_level, snmp_v3_username,
				snmp_v3_auth_protocol, snmp_v3_auth_password,
				snmp_v3_priv_protocol, snmp_v3_priv_password,
				device_template
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			RETURNING id`,
			req.Name, cfg.IP, cfg.Community, enabledInt,
			cfg.Version, cfg.Port,
			cfg.V3SecurityLevel, cfg.V3Username,
			cfg.V3AuthProtocol, cfg.V3AuthPassword,
			cfg.V3PrivProtocol, cfg.V3PrivPassword,
			deviceTemplate).Scan(&hostID)
		if err != nil {
			if db.IsUniqueViolation(err) {
				c.JSON(http.StatusConflict, gin.H{"error": "A host with this IP address already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save new host configuration"})
			return
		}
	}

	go func() {
		log.Printf("Spawning background SNMP (%s / %s) discovery & initial health poll for %s (%s:%d)...", cfg.Version, deviceTemplate, req.Name, cfg.IP, cfg.Port)
		if err := discoverAndSaveInterfaces(hostID, cfg); err != nil {
			log.Printf("Background interface discovery failed for host %s: %v", req.Name, err)
		} else {
			log.Printf("Background interface discovery successfully complete for %s!", req.Name)
		}
		if req.Enabled {
			if snap, err := snmptemplate.Collect(cfg, deviceTemplate); err == nil {
				SaveHealthSnapshot(hostID, snap)
			} else {
				log.Printf("Initial health poll failed for host %s: %v", req.Name, err)
			}
		}
	}()

	c.JSON(http.StatusOK, gin.H{"id": hostID, "message": "Host configuration saved and discovery started successfully"})
}

func testHostConnection(c *gin.Context) {
	var req hostPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "Invalid input data"})
		return
	}

	cfg := req.toSNMPConfig()
	if err := cfg.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}

	sysName, sysDescr, sysObjectID, err := snmpclient.TestConnection(cfg)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":                true,
		"sys_name":          sysName,
		"sys_descr":         sysDescr,
		"sys_object_id":     sysObjectID,
		"detected_template": snmptemplate.Detect(sysObjectID, sysDescr),
	})
}

func discoverHostInterfaces(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}

	hostID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid host ID"})
		return
	}

	var name string
	var cfg snmpclient.Config
	err = db.DB.QueryRow(`
		SELECT name, ip, community, snmp_version, snmp_port,
		       snmp_v3_security_level, snmp_v3_username,
		       snmp_v3_auth_protocol, snmp_v3_auth_password,
		       snmp_v3_priv_protocol, snmp_v3_priv_password
		FROM hosts WHERE id = ?`, hostID).Scan(
		&name, &cfg.IP, &cfg.Community, &cfg.Version, &cfg.Port,
		&cfg.V3SecurityLevel, &cfg.V3Username,
		&cfg.V3AuthProtocol, &cfg.V3AuthPassword,
		&cfg.V3PrivProtocol, &cfg.V3PrivPassword,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Host not found"})
		return
	}

	if err := discoverAndSaveInterfaces(hostID, cfg); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("SNMP discovery failed for %s: %v", name, err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Interfaces discovered successfully"})
}

func DeleteHost(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid host ID"})
		return
	}

	// 1. Delete the host from the hosts table (ON DELETE CASCADE removes child rows)
	_, err = db.DB.Exec("DELETE FROM hosts WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete host"})
		return
	}

	// 2. Cleanup: Delete any associated interfaces and health metrics
	_, _ = db.DB.Exec("DELETE FROM interfaces WHERE host_id = ?", id)
	_, _ = db.DB.Exec("DELETE FROM host_health_metrics WHERE host_id = ?", id)

	c.JSON(http.StatusOK, gin.H{"message": "Host deleted successfully"})
}

func getInterfaces(c *gin.Context) {
	hostIDStr := c.Query("host_id")

	var rows *sql.Rows
	var err error

	if hostIDStr != "" {
		hostID, parseErr := strconv.ParseInt(hostIDStr, 10, 64)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid host ID"})
			return
		}
		rows, err = db.DB.Query("SELECT id, host_id, index_num, name, monitoring FROM interfaces WHERE host_id = ?", hostID)
	} else {
		rows, err = db.DB.Query("SELECT id, host_id, index_num, name, monitoring FROM interfaces")
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch interfaces"})
		return
	}
	defer rows.Close()

	var interfaces []models.Interface

	for rows.Next() {
		var i models.Interface
		var monitoringInt int
		if err := rows.Scan(&i.ID, &i.HostID, &i.IndexNum, &i.Name, &monitoringInt); err != nil {
			continue
		}

		i.Monitoring = monitoringInt == 1
		interfaces = append(interfaces, i)
	}

	if interfaces == nil {
		interfaces = []models.Interface{}
	}

	c.JSON(http.StatusOK, interfaces)
}

func updateInterface(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}

	interfaceID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid interface ID"})
		return
	}

	var req struct {
		Monitoring bool `json:"monitoring"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	monitoringInt := 0
	if req.Monitoring {
		monitoringInt = 1
	}

	_, err = db.DB.Exec(`
		UPDATE interfaces 
		SET monitoring = ? 
		WHERE id = ?`, monitoringInt, interfaceID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update monitoring status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Interface updated successfully"})
}

// parseFlexibleDuration supports Go durations (5m, 1h, 24h) as well as day suffixes (1d, 7d, 30d).
func parseFlexibleDuration(raw string) (time.Duration, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasSuffix(s, "d") {
		daysStr := strings.TrimSuffix(s, "d")
		days, err := strconv.Atoi(daysStr)
		if err == nil && days > 0 && days <= 365 {
			return time.Duration(days) * 24 * time.Hour, true
		}
		return 0, false
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, false
	}
	return d, true
}

func getMetrics(c *gin.Context) {
	interfaceID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid interface ID"})
		return
	}
	durationStr := c.DefaultQuery("duration", "1h")
	isLivePoll := c.Query("live") == "1"

	var startTime, endTime time.Time
	isCustom := durationStr == "custom"

	// When LIVE mode or a fast refresh interval (< 60s) requests fresh data,
	// perform a quick rate-limited SNMP poll for this interface before reading.
	if isLivePoll && !isCustom {
		_ = poller.PollInterfaceNow(interfaceID)
	}

	if isCustom {
		startStr := c.Query("start")
		endStr := c.Query("end")

		var errStart, errEnd error
		startTime, errStart = time.Parse(time.RFC3339, startStr)
		if errStart != nil {
			startTime, errStart = time.ParseInLocation("2006-01-02T15:04", startStr, time.UTC)
		}

		endTime, errEnd = time.Parse(time.RFC3339, endStr)
		if errEnd != nil {
			endTime, errEnd = time.ParseInLocation("2006-01-02T15:04", endStr, time.UTC)
		}

		if errStart != nil || errEnd != nil || !endTime.After(startTime) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid custom date-time parameters"})
			return
		}
		startTime = startTime.UTC()
		endTime = endTime.UTC()
	} else {
		duration, ok := parseFlexibleDuration(durationStr)
		if !ok {
			duration = time.Hour
		}
		endTime = time.Now().UTC()
		startTime = endTime.Add(-duration)
	}

	timeDiff := endTime.Sub(startTime)

	// Zabbix-style adaptive bucketing so multi-day windows remain crisp and fast
	var bucketSec int
	var query string
	switch {
	case timeDiff > 7*24*time.Hour:
		bucketSec = 3600 // 1-hour buckets
		query = `
			SELECT AVG(download_mbps) AS download_mbps, AVG(upload_mbps) AS upload_mbps,
			       to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC'), 'YYYY-MM-DD"T"HH24:00:00"Z"') AS grouped_time
			FROM metrics
			WHERE interface_id = ?
			  AND timestamp >= ?
			  AND timestamp <= ?
			GROUP BY grouped_time
			ORDER BY grouped_time ASC`
	case timeDiff > 24*time.Hour:
		bucketSec = 900 // 15-minute buckets
		query = `
			SELECT AVG(download_mbps) AS download_mbps, AVG(upload_mbps) AS upload_mbps,
			       to_char(date_trunc('hour', timestamp AT TIME ZONE 'UTC') + (floor(extract(minute FROM timestamp AT TIME ZONE 'UTC') / 15) * interval '15 minutes'), 'YYYY-MM-DD"T"HH24:MI:00"Z"') AS grouped_time
			FROM metrics
			WHERE interface_id = ?
			  AND timestamp >= ?
			  AND timestamp <= ?
			GROUP BY grouped_time
			ORDER BY grouped_time ASC`
	default:
		bucketSec = 0 // raw samples
		query = `
			SELECT download_mbps, upload_mbps, timestamp
			FROM metrics
			WHERE interface_id = ?
			  AND timestamp >= ?
			  AND timestamp <= ?
			ORDER BY timestamp ASC`
	}

	dbRows, queryErr := db.DB.Query(query, interfaceID, startTime, endTime)
	if queryErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query historical metrics"})
		return
	}
	defer dbRows.Close()

	type MetricResponse struct {
		Download  float64 `json:"download_mbps"`
		Upload    float64 `json:"upload_mbps"`
		Timestamp string  `json:"timestamp"`
	}

	var metrics []MetricResponse

	for dbRows.Next() {
		var m MetricResponse
		var rawTimestamp interface{}
		if err := dbRows.Scan(&m.Download, &m.Upload, &rawTimestamp); err != nil {
			continue
		}

		m.Timestamp = formatRawTimestamp(rawTimestamp)
		if m.Timestamp == "" {
			continue
		}

		metrics = append(metrics, m)
	}

	if metrics == nil {
		metrics = []MetricResponse{}
	}

	c.Header("X-Window-Start", startTime.Format(time.RFC3339))
	c.Header("X-Window-End", endTime.Format(time.RFC3339))
	c.Header("X-Bucket-Seconds", strconv.Itoa(bucketSec))
	c.JSON(http.StatusOK, metrics)
}

func discoverAndSaveInterfaces(hostID int64, cfg snmpclient.Config) error {
	agent, err := snmpclient.Build(cfg, 10*time.Second, 3)
	if err != nil {
		return err
	}

	if err := agent.Connect(); err != nil {
		return err
	}
	defer agent.Conn.Close()

	type DiscoveredPort struct {
		Index string
		Name  string
	}

	walkPorts := func(baseOID string) ([]DiscoveredPort, error) {
		var ports []DiscoveredPort
		err := agent.Walk(baseOID, func(pdu gosnmp.SnmpPDU) error {
			oidParts := strings.Split(pdu.Name, ".")
			indexStr := oidParts[len(oidParts)-1]

			var name string
			switch pdu.Type {
			case gosnmp.OctetString:
				name = string(pdu.Value.([]byte))
			default:
				name = fmt.Sprintf("Interface-%s", indexStr)
			}

			name = strings.TrimSpace(name)
			if name == "" {
				name = fmt.Sprintf("Port-%s", indexStr)
			}

			ports = append(ports, DiscoveredPort{Index: indexStr, Name: name})
			return nil
		})
		return ports, err
	}

	// Prefer IF-MIB::ifName; fall back to IF-MIB::ifDescr for devices that omit ifName
	discoveredPorts, err := walkPorts(".1.3.6.1.2.1.31.1.1.1.1")
	if err != nil || len(discoveredPorts) == 0 {
		fallbackPorts, fbErr := walkPorts(".1.3.6.1.2.1.2.2.1.2")
		if fbErr == nil && len(fallbackPorts) > 0 {
			discoveredPorts = fallbackPorts
			err = nil
		} else if err != nil {
			return err
		}
	}

	tx, err := db.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO interfaces (host_id, index_num, name, monitoring) 
		VALUES (?, ?, ?, 0)
		ON CONFLICT(host_id, index_num) DO UPDATE SET name=excluded.name`)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	for _, port := range discoveredPorts {
		idxNum, convErr := strconv.Atoi(port.Index)
		if convErr != nil {
			continue
		}
		if _, err := stmt.Exec(hostID, idxNum, port.Name); err != nil {
			log.Printf("Failed to save interface index %s: %v", port.Index, err)
		}
	}

	return tx.Commit()
}

func GetDatabaseStats(c *gin.Context) {
	var sizeInBytes int64
	if err := db.DB.QueryRow("SELECT pg_database_size(current_database())").Scan(&sizeInBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read PostgreSQL database size"})
		return
	}
	sizeInMB := float64(sizeInBytes) / (1024 * 1024)

	var pgVersion string
	_ = db.DB.QueryRow("SHOW server_version").Scan(&pgVersion)

	var metricsCount int64
	_ = db.DB.QueryRow("SELECT COUNT(*) FROM metrics").Scan(&metricsCount)

	var hostsCount int
	_ = db.DB.QueryRow("SELECT COUNT(*) FROM hosts").Scan(&hostsCount)

	var retentionDays string
	err := db.DB.QueryRow("SELECT value FROM settings WHERE key = 'data_retention_days'").Scan(&retentionDays)
	if err != nil || retentionDays == "" {
		retentionDays = "7"
	}

	redisConnected, redisAddr, redisKeys, redisMemory := db.RedisStats()

	c.JSON(http.StatusOK, gin.H{
		"db_engine":        "PostgreSQL",
		"postgres_version": pgVersion,
		"database_size_mb": fmt.Sprintf("%.2f MB", sizeInMB),
		"total_metrics":    metricsCount,
		"total_hosts":      hostsCount,
		"retention_days":   retentionDays,
		"redis_connected":  redisConnected,
		"redis_addr":       redisAddr,
		"redis_keys":       redisKeys,
		"redis_memory":     redisMemory,
	})
}

func SaveDatabaseSettings(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}

	var req struct {
		RetentionDays int `json:"retention_days"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	stmt := `INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value;`
	_, err := db.DB.Exec(stmt, "data_retention_days", fmt.Sprintf("%d", req.RetentionDays))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save retention policy"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data retention policy saved successfully!"})
}

func PurgeMetrics(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Read-only access"})
		return
	}

	var req struct {
		RetentionDays int `json:"retention_days"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	var err error
	if req.RetentionDays <= 0 {
		_, err = db.DB.Exec("DELETE FROM metrics")
	} else {
		cutoff := time.Now().UTC().AddDate(0, 0, -req.RetentionDays)
		_, err = db.DB.Exec("DELETE FROM metrics WHERE timestamp < ?", cutoff)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete historical data"})
		return
	}

	// Also purge Device Monitor heartbeats, host health metrics, ping performance samples, and speedtests
	if req.RetentionDays <= 0 {
		_, _ = db.DB.Exec("DELETE FROM ping_heartbeats")
		_, _ = db.DB.Exec("DELETE FROM host_health_metrics")
		_, _ = db.DB.Exec("DELETE FROM perf_samples")
		_, _ = db.DB.Exec("DELETE FROM perf_events")
		_, _ = db.DB.Exec("DELETE FROM speedtest_results")
	} else {
		cutoff := time.Now().UTC().AddDate(0, 0, -req.RetentionDays)
		_, _ = db.DB.Exec("DELETE FROM ping_heartbeats WHERE timestamp < ?", cutoff)
		_, _ = db.DB.Exec("DELETE FROM host_health_metrics WHERE timestamp < ?", cutoff)
		_, _ = db.DB.Exec("DELETE FROM perf_samples WHERE timestamp < ?", cutoff)
		_, _ = db.DB.Exec("DELETE FROM perf_events WHERE timestamp < ?", cutoff)
		_, _ = db.DB.Exec("DELETE FROM speedtest_results WHERE timestamp < ?", cutoff)
	}

	_, err = db.DB.Exec("VACUUM ANALYZE")
	if err != nil {
		log.Printf("Warning: VACUUM ANALYZE operation failed: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Database history cleaned and optimized successfully"})
}

// ==============================================================================
// DASHBOARD CONFIGURATION HANDLERS
// ==============================================================================

func GetDashboardConfig(c *gin.Context) {
	userID := c.GetInt("userID")
	var configJSON string

	err := db.DB.QueryRow("SELECT config_json FROM user_dashboards WHERE user_id = ?", userID).Scan(&configJSON)
	if err != nil {
		if err == sql.ErrNoRows {
			// User has no saved config yet, return an empty response
			c.JSON(http.StatusOK, gin.H{"config": ""})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch dashboard config"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"config": configJSON})
}

func SaveDashboardConfig(c *gin.Context) {
	userID := c.GetInt("userID")

	var req struct {
		Config string `json:"config" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	// Upsert: Insert if new, Update if exists
	stmt := `
		INSERT INTO user_dashboards (user_id, config_json) 
		VALUES (?, ?) 
		ON CONFLICT(user_id) DO UPDATE SET config_json=excluded.config_json`

	_, err := db.DB.Exec(stmt, userID, req.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save dashboard config"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Dashboard config saved successfully"})
}
