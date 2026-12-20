package notify

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendTelegramMarkdownFallbackOn400(t *testing.T) {
	attempts := 0
	var gotPlainText bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)

		if payload["parse_mode"] == "Markdown" {
			// Simulate Telegram rejecting unescaped underscore in container name
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"ok":false,"description":"Bad Request: can't parse entities"}`))
			return
		}
		gotPlainText = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	prevBase := telegramBaseURL
	telegramBaseURL = srv.URL
	defer func() { telegramBaseURL = prevBase }()

	err := sendTelegram("test-token", "12345", "🔴 *opennetwork* container `my_app_1` is OFFLINE")
	if err != nil {
		t.Fatalf("expected fallback to succeed, got error: %v", err)
	}
	if attempts != 2 || !gotPlainText {
		t.Fatalf("expected 2 attempts with plain-text fallback, got attempts=%d gotPlainText=%v", attempts, gotPlainText)
	}
}
