package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"opennetwork/internal/db"
	"opennetwork/internal/totp"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func setupTwoFactorTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	if err := db.InitTestDB(); err != nil {
		t.Fatalf("InitTestDB failed: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	_, err := db.DB.Exec(
		`INSERT INTO users (username, password_hash, role) VALUES ('admin', ?, 'admin'), ('alice', ?, 'admin'), ('bob', ?, 'guest')`,
		string(hash), string(hash), string(hash),
	)
	if err != nil {
		t.Fatalf("seed users failed: %v", err)
	}

	r := gin.New()
	r.POST("/api/auth/login", LoginHandler)
	r.POST("/api/auth/verify-2fa", VerifyTwoFactorLogin)

	protected := r.Group("/api")
	protected.Use(AuthMiddleware())
	{
		protected.GET("/auth/2fa/status", GetTwoFactorStatus)
		protected.POST("/auth/2fa/setup", SetupTwoFactor)
		protected.POST("/auth/2fa/enable", EnableTwoFactor)
		protected.POST("/auth/2fa/disable", DisableTwoFactor)
		protected.POST("/auth/2fa/backup-codes", RegenerateBackupCodes)
		protected.GET("/users", GetUsers)
		protected.POST("/users/:id/reset-2fa", AdminResetUserTwoFactor)
	}
	return r
}

func TestTwoFactorFullLifecycleAndAdminRecovery(t *testing.T) {
	r := setupTwoFactorTestRouter(t)

	login := func(username, password string) (int, map[string]interface{}) {
		w := doDashJSON(r, "POST", "/api/auth/login", map[string]string{
			"username": username,
			"password": password,
		})
		var m map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}

	authed := func(method, path, token string, body interface{}) (int, map[string]interface{}) {
		var raw string
		if body != nil {
			b, _ := json.Marshal(body)
			raw = string(b)
		}
		req, _ := http.NewRequest(method, path, strings.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var m map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}

	// 1. Guest (bob) logs in without 2FA -> receives session token immediately
	code, resp := login("bob", "secret123")
	if code != http.StatusOK || resp["token"] == nil {
		t.Fatalf("bob initial login failed: %d %+v", code, resp)
	}
	bobToken := resp["token"].(string)

	// 2. Bob starts 2FA setup: wrong password rejected, right password succeeds
	if c, _ := authed("POST", "/api/auth/2fa/setup", bobToken, map[string]string{"password": "wrong"}); c != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", c)
	}
	code, setupResp := authed("POST", "/api/auth/2fa/setup", bobToken, map[string]string{"password": "secret123"})
	if code != http.StatusOK || setupResp["secret"] == nil || setupResp["otpauth_url"] == nil {
		t.Fatalf("bob 2FA setup failed: %d %+v", code, setupResp)
	}
	bobSecret := setupResp["secret"].(string)

	// 3. Bob tries enabling with invalid code -> rejected; valid live TOTP code -> activated + 8 backup codes
	if c, _ := authed("POST", "/api/auth/2fa/enable", bobToken, map[string]string{"code": "000000"}); c != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong TOTP code during enable, got %d", c)
	}
	liveCode, err := totp.GenerateCode(bobSecret, time.Now())
	if err != nil {
		t.Fatalf("GenerateCode failed: %v", err)
	}
	code, enableResp := authed("POST", "/api/auth/2fa/enable", bobToken, map[string]string{"code": liveCode})
	if code != http.StatusOK || enableResp["enabled"] != true {
		t.Fatalf("bob 2FA enable failed: %d %+v", code, enableResp)
	}
	rawCodes := enableResp["backup_codes"].([]interface{})
	if len(rawCodes) != 8 {
		t.Fatalf("expected 8 backup codes, got %d", len(rawCodes))
	}
	backupCode1 := rawCodes[0].(string)

	// 4. Bob logs in again -> receives requires_2fa=true + challenge_token (NO session token)
	code, login2 := login("bob", "secret123")
	if code != http.StatusOK || login2["requires_2fa"] != true || login2["token"] != nil || login2["challenge_token"] == nil {
		t.Fatalf("expected 2FA challenge for bob, got %d %+v", code, login2)
	}
	challenge := login2["challenge_token"].(string)

	// Invalid 2FA code fails
	if c, _ := authed("POST", "/api/auth/verify-2fa", "", map[string]string{"challenge_token": challenge, "code": "999999"}); c != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad 2FA code, got %d", c)
	}

	// Valid TOTP code completes login
	liveCode, _ = totp.GenerateCode(bobSecret, time.Now())
	code, verified := authed("POST", "/api/auth/verify-2fa", "", map[string]string{"challenge_token": challenge, "code": liveCode})
	if code != http.StatusOK || verified["token"] == nil || verified["used_backup_code"] != false {
		t.Fatalf("expected TOTP verify success, got %d %+v", code, verified)
	}

	// 5. Login with one-time backup code works ONCE and cannot be reused
	_, login3 := login("bob", "secret123")
	ch3 := login3["challenge_token"].(string)
	code, verBackup := authed("POST", "/api/auth/verify-2fa", "", map[string]string{"challenge_token": ch3, "code": backupCode1})
	if code != http.StatusOK || verBackup["used_backup_code"] != true {
		t.Fatalf("expected backup code verify success, got %d %+v", code, verBackup)
	}
	_, login4 := login("bob", "secret123")
	ch4 := login4["challenge_token"].(string)
	if c, _ := authed("POST", "/api/auth/verify-2fa", "", map[string]string{"challenge_token": ch4, "code": backupCode1}); c != http.StatusUnauthorized {
		t.Fatalf("expected reused backup code to fail with 401, got %d", c)
	}

	// 6. Brute-force protection invalidates challenge after 5 failed attempts (429)
	for i := 0; i < 4; i++ {
		c, _ := authed("POST", "/api/auth/verify-2fa", "", map[string]string{"challenge_token": ch4, "code": "000001"})
		if i < 3 && c != http.StatusUnauthorized {
			t.Fatalf("attempt %d expected 401, got %d", i+2, c)
		}
		if i == 3 && c != http.StatusTooManyRequests {
			t.Fatalf("5th failed attempt expected 429, got %d", c)
		}
	}

	// 7. Admin (alice) can reset bob's 2FA, but cannot reset Sudo (id=1); guest (bob) cannot reset anyone
	_, aliceLogin := login("alice", "secret123")
	aliceToken := aliceLogin["token"].(string)
	if c, _ := authed("POST", "/api/users/1/reset-2fa", aliceToken, nil); c != http.StatusForbidden {
		t.Fatalf("expected 403 for non-sudo alice resetting sudo 2FA, got %d", c)
	}
	if c, _ := authed("POST", "/api/users/3/reset-2fa", bobToken, nil); c != http.StatusForbidden {
		t.Fatalf("expected 403 for guest bob calling admin reset-2fa, got %d", c)
	}
	if c, _ := authed("POST", "/api/users/3/reset-2fa", aliceToken, nil); c != http.StatusOK {
		t.Fatalf("expected 200 for admin alice resetting bob 2FA, got %d", c)
	}

	// After reset, bob logs in without 2FA challenge again
	code, afterReset := login("bob", "secret123")
	if code != http.StatusOK || afterReset["token"] == nil || afterReset["requires_2fa"] != nil {
		t.Fatalf("expected normal login for bob after reset, got %d %+v", code, afterReset)
	}

	// 8. Sudo (admin) enables and then self-disables 2FA cleanly
	_, sudoLogin := login("admin", "secret123")
	sudoToken := sudoLogin["token"].(string)
	_, sSetup := authed("POST", "/api/auth/2fa/setup", sudoToken, map[string]string{"password": "secret123"})
	sudoSecret := sSetup["secret"].(string)
	sudoCode, _ := totp.GenerateCode(sudoSecret, time.Now())
	if c, _ := authed("POST", "/api/auth/2fa/enable", sudoToken, map[string]string{"code": sudoCode}); c != http.StatusOK {
		t.Fatalf("sudo enable 2FA failed: %d", c)
	}
	if c, _ := authed("POST", "/api/auth/2fa/disable", sudoToken, map[string]string{"password": "secret123", "code": sudoCode}); c != http.StatusOK {
		t.Fatalf("sudo disable 2FA failed: %d", c)
	}
	_, st := authed("GET", "/api/auth/2fa/status", sudoToken, nil)
	if st["enabled"] != false || fmt.Sprintf("%v", st["backup_codes_remaining"]) != "0" {
		t.Fatalf("expected sudo 2FA disabled with 0 backup codes, got %+v", st)
	}
}
