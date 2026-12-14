// Package notify delivers alert messages to the globally configured
// notification channels (Telegram, Mattermost). Shared by all tools.
package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"opennetwork/internal/db"
)

var client = &http.Client{Timeout: 10 * time.Second}

func setting(key string) string {
	var val string
	db.DB.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&val)
	return val
}

// Dispatch sends msg to every enabled channel asynchronously.
func Dispatch(msg string) {
	if setting("telegram_enabled") == "true" {
		token, chatID := setting("telegram_bot_token"), setting("telegram_chat_id")
		if token != "" && chatID != "" {
			go func() {
				if err := sendTelegram(token, chatID, msg); err != nil {
					log.Printf("[notify] telegram failed: %v", err)
				}
			}()
		}
	}
	if setting("mattermost_enabled") == "true" {
		url, channel := setting("mattermost_webhook_url"), setting("mattermost_channel")
		if url != "" {
			go func() {
				if err := sendMattermost(url, channel, msg); err != nil {
					log.Printf("[notify] mattermost failed: %v", err)
				}
			}()
		}
	}
}

func sendTelegram(token, chatID, text string) error {
	body, _ := json.Marshal(map[string]string{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	})
	resp, err := client.Post(fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token), "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func sendMattermost(webhookURL, channel, text string) error {
	payload := map[string]string{"text": text}
	if channel != "" {
		payload["channel"] = channel
	}
	body, _ := json.Marshal(payload)
	resp, err := client.Post(webhookURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
