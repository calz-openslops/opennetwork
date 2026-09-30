package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"project-hermes/internal/db"

	"github.com/gin-gonic/gin"
)

type MattermostSettings struct {
	WebhookURL string `json:"webhook_url"`
	Channel    string `json:"channel"` // Optional: Override default webhook channel
	Enabled    bool   `json:"enabled"`
}

// 1. Fetch Current Mattermost Settings
func GetMattermostSettings(c *gin.Context) {
	var settings MattermostSettings

	// Helper function to get a value from the DB safely
	getValue := func(key string) string {
		var val string
		db.DB.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&val)
		return val
	}

	settings.WebhookURL = getValue("mattermost_webhook_url")
	settings.Channel = getValue("mattermost_channel")
	settings.Enabled = getValue("mattermost_enabled") == "true"

	c.JSON(http.StatusOK, settings)
}

// 2. Save Settings from the UI
func SaveMattermostSettings(c *gin.Context) {
	var req MattermostSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	enabledStr := "false"
	if req.Enabled {
		enabledStr = "true"
	}

	// Insert or Replace settings in the database
	stmt := `INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value;`
	db.DB.Exec(stmt, "mattermost_webhook_url", req.WebhookURL)
	db.DB.Exec(stmt, "mattermost_channel", req.Channel)
	db.DB.Exec(stmt, "mattermost_enabled", enabledStr)

	c.JSON(http.StatusOK, gin.H{"message": "Mattermost settings saved successfully"})
}

// 3. The "Test Connection" Trigger
func TestMattermostConnection(c *gin.Context) {
	var req MattermostSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	if req.WebhookURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Webhook URL is required"})
		return
	}

	err := sendMattermostMessage(req.WebhookURL, req.Channel, "✅ **Hermes Bandwidth Monitor**\nTest connection successful! Your Mattermost integration is online.")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send message: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Test message sent!"})
}

// The actual HTTP request to Mattermost's Webhook API
func sendMattermostMessage(webhookURL, channel, text string) error {
	payload := map[string]string{
		"text": text,
	}

	// Only add channel if one is explicitly provided to override the webhook default
	if channel != "" {
		payload["channel"] = channel
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("mattermost API rejected the request with status: %d", resp.StatusCode)
	}
	return nil
}
