package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"opennetwork/internal/db"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const defaultDashboardName = "Default Dashboard"

// DashboardItem represents a Tool 1 dashboard visible to the authenticated user.
type DashboardItem struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Config    string `json:"config"`
	IsDefault bool   `json:"is_default"`
	IsPrimary bool   `json:"is_primary"`
	CanEdit   bool   `json:"can_edit"`
	CanDelete bool   `json:"can_delete"`
	UpdatedAt string `json:"updated_at"`
}

// isSudoAccount returns true for the system's Sudo Administrator (the seeded admin account).
func isSudoAccount(userID int, username, role string) bool {
	return role == "admin" && (userID == 1 || strings.EqualFold(username, "admin"))
}

func isSudoContext(c *gin.Context) bool {
	return isSudoAccount(c.GetInt("userID"), c.GetString("username"), c.GetString("role"))
}

// ensureDefaultDashboard guarantees the system-wide Sudo Default Dashboard exists,
// migrating any legacy Sudo user_dashboards config on first run.
func ensureDefaultDashboard() (int64, error) {
	var id int64
	err := db.DB.QueryRow("SELECT id FROM dashboards WHERE is_default = 1 LIMIT 1").Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}

	// Check if Sudo had a legacy dashboard config in user_dashboards and preserve it
	initialConfig := "{}"
	var legacyCfg string
	legacyErr := db.DB.QueryRow(`
		SELECT ud.config_json
		FROM user_dashboards ud
		JOIN users u ON u.id = ud.user_id
		WHERE u.id = 1 OR LOWER(u.username) = 'admin'
		ORDER BY CASE WHEN LOWER(u.username) = 'admin' THEN 0 ELSE 1 END, u.id ASC
		LIMIT 1`).Scan(&legacyCfg)
	if legacyErr == nil && strings.TrimSpace(legacyCfg) != "" && json.Valid([]byte(legacyCfg)) {
		initialConfig = legacyCfg
	}

	// Insert with ON CONFLICT DO NOTHING in case two requests race on first boot
	_, _ = db.DB.Exec(`
		INSERT INTO dashboards (owner_user_id, name, config_json, is_default)
		VALUES (NULL, ?, ?, 1)
		ON CONFLICT DO NOTHING`, defaultDashboardName, initialConfig)

	if err := db.DB.QueryRow("SELECT id FROM dashboards WHERE is_default = 1 LIMIT 1").Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

// resolvePrimaryDashboardID returns the user's primary dashboard ID if valid and accessible,
// otherwise falls back to defaultID.
func resolvePrimaryDashboardID(userID int64, defaultID int64) int64 {
	var prefID sql.NullInt64
	err := db.DB.QueryRow("SELECT primary_dashboard_id FROM user_dashboard_prefs WHERE user_id = ?", userID).Scan(&prefID)
	if err != nil || !prefID.Valid {
		return defaultID
	}

	// Verify the referenced dashboard still exists and belongs to this user or is the default
	var validID int64
	err = db.DB.QueryRow(`
		SELECT id FROM dashboards
		WHERE id = ? AND (is_default = 1 OR owner_user_id = ?)`, prefID.Int64, userID).Scan(&validID)
	if err != nil {
		return defaultID
	}
	return validID
}

func formatDashboardTimestamp(raw interface{}) string {
	switch v := raw.(type) {
	case time.Time:
		return v.UTC().Format(time.RFC3339)
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return ""
	}
}

// GetDashboards lists the Sudo Default Dashboard plus the current user's custom dashboards.
func GetDashboards(c *gin.Context) {
	userID := int64(c.GetInt("userID"))
	sudo := isSudoContext(c)

	defaultID, err := ensureDefaultDashboard()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize default dashboard"})
		return
	}

	primaryID := resolvePrimaryDashboardID(userID, defaultID)

	rows, err := db.DB.Query(`
		SELECT id, owner_user_id, name, config_json, is_default, updated_at
		FROM dashboards
		WHERE is_default = 1 OR owner_user_id = ?
		ORDER BY is_default DESC, id ASC`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch dashboards"})
		return
	}
	defer rows.Close()

	dashboards := make([]DashboardItem, 0)
	for rows.Next() {
		var item DashboardItem
		var ownerID sql.NullInt64
		var isDefaultInt int
		var updatedRaw interface{}
		if err := rows.Scan(&item.ID, &ownerID, &item.Name, &item.Config, &isDefaultInt, &updatedRaw); err != nil {
			continue
		}
		item.IsDefault = isDefaultInt == 1
		item.IsPrimary = item.ID == primaryID
		if item.IsDefault {
			item.CanEdit = sudo
			item.CanDelete = false
		} else {
			isOwner := ownerID.Valid && ownerID.Int64 == userID
			item.CanEdit = isOwner
			item.CanDelete = isOwner
		}
		item.UpdatedAt = formatDashboardTimestamp(updatedRaw)
		dashboards = append(dashboards, item)
	}

	c.JSON(http.StatusOK, gin.H{
		"dashboards":           dashboards,
		"default_dashboard_id": defaultID,
		"primary_dashboard_id": primaryID,
		"is_sudo":              sudo,
	})
}

// CreateDashboard allows any authenticated user to create a personal named dashboard.
func CreateDashboard(c *gin.Context) {
	userID := int64(c.GetInt("userID"))

	var req struct {
		Name       string `json:"name"`
		Config     string `json:"config"`
		SetPrimary bool   `json:"set_primary"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid dashboard payload"})
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dashboard name is required"})
		return
	}
	if len(name) > 80 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dashboard name must be 80 characters or fewer"})
		return
	}

	cfg := strings.TrimSpace(req.Config)
	if cfg == "" {
		cfg = "{}"
	} else if !json.Valid([]byte(cfg)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dashboard config must be valid JSON"})
		return
	}

	var newID int64
	var updatedRaw interface{}
	err := db.DB.QueryRow(`
		INSERT INTO dashboards (owner_user_id, name, config_json, is_default)
		VALUES (?, ?, ?, 0)
		RETURNING id, updated_at`, userID, name, cfg).Scan(&newID, &updatedRaw)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create dashboard"})
		return
	}

	if req.SetPrimary {
		_, _ = db.DB.Exec(`
			INSERT INTO user_dashboard_prefs (user_id, primary_dashboard_id)
			VALUES (?, ?)
			ON CONFLICT(user_id) DO UPDATE SET primary_dashboard_id = excluded.primary_dashboard_id`,
			userID, newID)
	}

	c.JSON(http.StatusCreated, DashboardItem{
		ID:        newID,
		Name:      name,
		Config:    cfg,
		IsDefault: false,
		IsPrimary: req.SetPrimary,
		CanEdit:   true,
		CanDelete: true,
		UpdatedAt: formatDashboardTimestamp(updatedRaw),
	})
}

// UpdateDashboard updates a dashboard's name and/or config.
// Only Sudo can edit the Default Dashboard; users can only edit their own dashboards.
func UpdateDashboard(c *gin.Context) {
	userID := int64(c.GetInt("userID"))
	sudo := isSudoContext(c)

	dashID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || dashID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid dashboard ID"})
		return
	}

	var ownerID sql.NullInt64
	var currentName, currentConfig string
	var isDefaultInt int
	err = db.DB.QueryRow(`
		SELECT owner_user_id, name, config_json, is_default
		FROM dashboards WHERE id = ?`, dashID).Scan(&ownerID, &currentName, &currentConfig, &isDefaultInt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dashboard not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load dashboard"})
		return
	}

	isDefault := isDefaultInt == 1
	if isDefault {
		if !sudo {
			c.JSON(http.StatusForbidden, gin.H{"error": "Only the Sudo Administrator can modify the default dashboard"})
			return
		}
	} else if !ownerID.Valid || ownerID.Int64 != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only modify your own dashboards"})
		return
	}

	var req struct {
		Name   *string `json:"name"`
		Config *string `json:"config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	nextName := currentName
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Dashboard name cannot be empty"})
			return
		}
		if len(trimmed) > 80 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Dashboard name must be 80 characters or fewer"})
			return
		}
		nextName = trimmed
	}

	nextConfig := currentConfig
	if req.Config != nil {
		trimmed := strings.TrimSpace(*req.Config)
		if trimmed == "" {
			trimmed = "{}"
		} else if !json.Valid([]byte(trimmed)) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Dashboard config must be valid JSON"})
			return
		}
		nextConfig = trimmed
	}

	var updatedRaw interface{}
	err = db.DB.QueryRow(`
		UPDATE dashboards
		SET name = ?, config_json = ?, updated_at = NOW()
		WHERE id = ?
		RETURNING updated_at`, nextName, nextConfig, dashID).Scan(&updatedRaw)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update dashboard"})
		return
	}

	defaultID, _ := ensureDefaultDashboard()
	primaryID := resolvePrimaryDashboardID(userID, defaultID)

	c.JSON(http.StatusOK, DashboardItem{
		ID:        dashID,
		Name:      nextName,
		Config:    nextConfig,
		IsDefault: isDefault,
		IsPrimary: dashID == primaryID,
		CanEdit:   true,
		CanDelete: !isDefault,
		UpdatedAt: formatDashboardTimestamp(updatedRaw),
	})
}

// DeleteDashboard removes a user's personal custom dashboard. The Default Dashboard cannot be deleted.
func DeleteDashboard(c *gin.Context) {
	userID := int64(c.GetInt("userID"))

	dashID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || dashID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid dashboard ID"})
		return
	}

	var ownerID sql.NullInt64
	var isDefaultInt int
	err = db.DB.QueryRow("SELECT owner_user_id, is_default FROM dashboards WHERE id = ?", dashID).Scan(&ownerID, &isDefaultInt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dashboard not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load dashboard"})
		return
	}

	if isDefaultInt == 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "The default dashboard cannot be deleted"})
		return
	}
	if !ownerID.Valid || ownerID.Int64 != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only delete your own dashboards"})
		return
	}

	if _, err := db.DB.Exec("DELETE FROM dashboards WHERE id = ?", dashID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete dashboard"})
		return
	}

	defaultID, _ := ensureDefaultDashboard()
	primaryID := resolvePrimaryDashboardID(userID, defaultID)

	c.JSON(http.StatusOK, gin.H{
		"message":              "Dashboard deleted successfully",
		"primary_dashboard_id": primaryID,
	})
}

// SetPrimaryDashboard marks either the Default Dashboard or one of the caller's own dashboards
// as the caller's primary login dashboard.
func SetPrimaryDashboard(c *gin.Context) {
	userID := int64(c.GetInt("userID"))

	dashID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || dashID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid dashboard ID"})
		return
	}

	var ownerID sql.NullInt64
	var isDefaultInt int
	err = db.DB.QueryRow("SELECT owner_user_id, is_default FROM dashboards WHERE id = ?", dashID).Scan(&ownerID, &isDefaultInt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dashboard not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load dashboard"})
		return
	}

	if isDefaultInt != 1 && (!ownerID.Valid || ownerID.Int64 != userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You cannot set another user's dashboard as primary"})
		return
	}

	_, err = db.DB.Exec(`
		INSERT INTO user_dashboard_prefs (user_id, primary_dashboard_id)
		VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET primary_dashboard_id = excluded.primary_dashboard_id`,
		userID, dashID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save primary dashboard preference"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"primary_dashboard_id": dashID,
		"message":              "Primary dashboard updated",
	})
}

// ==============================================================================
// LEGACY SINGLE-DASHBOARD ENDPOINTS (Backward Compatibility)
// ==============================================================================

func GetDashboardConfig(c *gin.Context) {
	userID := int64(c.GetInt("userID"))
	defaultID, err := ensureDefaultDashboard()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize default dashboard"})
		return
	}
	primaryID := resolvePrimaryDashboardID(userID, defaultID)

	var configJSON string
	err = db.DB.QueryRow("SELECT config_json FROM dashboards WHERE id = ?", primaryID).Scan(&configJSON)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch dashboard config"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"config": configJSON})
}

func SaveDashboardConfig(c *gin.Context) {
	userID := int64(c.GetInt("userID"))
	sudo := isSudoContext(c)

	var req struct {
		Config string `json:"config" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	if !json.Valid([]byte(req.Config)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dashboard config must be valid JSON"})
		return
	}

	defaultID, err := ensureDefaultDashboard()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize default dashboard"})
		return
	}
	primaryID := resolvePrimaryDashboardID(userID, defaultID)

	if primaryID == defaultID && !sudo {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only the Sudo Administrator can modify the default dashboard"})
		return
	}

	if _, err := db.DB.Exec("UPDATE dashboards SET config_json = ?, updated_at = NOW() WHERE id = ?", req.Config, primaryID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save dashboard config"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Dashboard config saved successfully"})
}
