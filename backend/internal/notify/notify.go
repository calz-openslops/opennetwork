// Package notify delivers alert messages to the globally configured
// notification channels (Telegram, Mattermost). Shared by all tools.
package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"opennetwork/internal/db"
)

var (
	client          = &http.Client{Timeout: 10 * time.Second}
	telegramBaseURL = "https://api.telegram.org"

	hookMu       sync.RWMutex
	dispatchHook func(msg string)
)

// SetTestHook installs an optional synchronous hook used by unit tests to capture
// dispatched alert messages without making network requests. Pass nil to clear.
func SetTestHook(fn func(msg string)) {
	hookMu.Lock()
	defer hookMu.Unlock()
	dispatchHook = fn
}

func setting(key string) string {
	if db.DB == nil {
		return ""
	}
	var val string
	_ = db.DB.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&val)
	return val
}

// FormatCapSuffix returns a concise badge indicating alert count against the configured cap.
// cap == 0 means unlimited; cap == 1 omits the suffix for single-shot alerts.
func FormatCapSuffix(sent, cap int) string {
	if cap > 1 {
		if sent >= cap {
			return fmt.Sprintf("\n🔕 Alert %d/%d (cap reached — muted until recovered)", sent, cap)
		}
		return fmt.Sprintf("\n🔔 Alert %d/%d", sent, cap)
	}
	if cap == 0 && sent > 1 {
		return fmt.Sprintf("\n🔔 Reminder #%d (no cap)", sent)
	}
	return ""
}

// Dispatch sends msg to every enabled channel asynchronously.
func Dispatch(msg string) {
	hookMu.RLock()
	hook := dispatchHook
	hookMu.RUnlock()
	if hook != nil {
		hook(msg)
		return
	}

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
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", telegramBaseURL, token)

	// Try Markdown first; if Telegram rejects entity parsing (HTTP 400 — common when
	// monitor/container names or error messages contain underscores "_"), retry as plain text
	// so no alert or recovery notification is ever dropped.
	status, respBody, err := postJSON(endpoint, map[string]string{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	})
	if err != nil {
		return err
	}
	if status == http.StatusOK {
		return nil
	}
	if status == http.StatusBadRequest {
		log.Printf("[notify] telegram Markdown rejected (400: %s); retrying as plain text", respBody)
		status2, respBody2, err2 := postJSON(endpoint, map[string]string{
			"chat_id": chatID,
			"text":    text,
		})
		if err2 != nil {
			return err2
		}
		if status2 == http.StatusOK {
			return nil
		}
		return fmt.Errorf("plain-text retry status %d: %s", status2, respBody2)
	}
	return fmt.Errorf("status %d: %s", status, respBody)
}

func sendMattermost(webhookURL, channel, text string) error {
	payload := map[string]string{"text": text}
	if channel != "" {
		payload["channel"] = channel
	}
	status, respBody, err := postJSON(webhookURL, payload)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("status %d: %s", status, respBody)
	}
	return nil
}

func postJSON(endpoint string, payload map[string]string) (int, string, error) {
	body, _ := json.Marshal(payload)
	resp, err := client.Post(endpoint, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return resp.StatusCode, string(raw), nil
}
