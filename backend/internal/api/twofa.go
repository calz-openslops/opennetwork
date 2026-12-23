package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"opennetwork/internal/db"
	"opennetwork/internal/totp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	twoFactorIssuer      = "opennetwork"
	maxTwoFactorAttempts = 5
	challengeTTL         = 5 * time.Minute
	backupCodeCount      = 8
)

func createSessionForUser(userID int, username, role string) (string, error) {
	randBytes := make([]byte, 24)
	if _, err := rand.Read(randBytes); err != nil {
		return "", err
	}
	token := hex.EncodeToString(randBytes)
	expiration := time.Now().UTC().Add(7 * 24 * time.Hour)

	if _, err := db.DB.Exec("INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)", token, userID, expiration); err != nil {
		return "", err
	}

	db.CacheSession(token, db.CachedSession{
		UserID:   userID,
		Username: username,
		Role:     role,
	}, 2*time.Minute)

	return token, nil
}

func createTwoFactorChallenge(userID int) (string, error) {
	_, _ = db.DB.Exec("DELETE FROM two_factor_challenges WHERE expires_at < NOW()")

	randBytes := make([]byte, 24)
	if _, err := rand.Read(randBytes); err != nil {
		return "", err
	}
	challengeToken := hex.EncodeToString(randBytes)
	expiresAt := time.Now().UTC().Add(challengeTTL)

	if _, err := db.DB.Exec(
		"INSERT INTO two_factor_challenges (token, user_id, attempts, expires_at) VALUES (?, ?, 0, ?)",
		challengeToken, userID, expiresAt,
	); err != nil {
		return "", err
	}
	return challengeToken, nil
}

// verifyUserBackupCode checks whether rawCode matches any unused backup code for userID
// and marks that backup code as consumed when matched.
func verifyUserBackupCode(userID int, rawCode string) bool {
	normalized := totp.NormalizeCode(rawCode)
	if len(normalized) < 6 {
		return false
	}

	rows, err := db.DB.Query("SELECT id, code_hash FROM user_backup_codes WHERE user_id = ? AND used = 0", userID)
	if err != nil {
		return false
	}
	defer rows.Close()

	type rowItem struct {
		id   int64
		hash string
	}
	var candidates []rowItem
	for rows.Next() {
		var r rowItem
		if rows.Scan(&r.id, &r.hash) == nil {
			candidates = append(candidates, r)
		}
	}

	for _, cand := range candidates {
		if bcrypt.CompareHashAndPassword([]byte(cand.hash), []byte(normalized)) == nil {
			res, err := db.DB.Exec("UPDATE user_backup_codes SET used = 1 WHERE id = ? AND used = 0", cand.id)
			if err == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					return true
				}
			}
		}
	}
	return false
}

func replaceUserBackupCodes(userID int) ([]string, error) {
	codes, err := totp.GenerateBackupCodes(backupCodeCount)
	if err != nil {
		return nil, err
	}

	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec("DELETE FROM user_backup_codes WHERE user_id = ?", userID); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	for _, code := range codes {
		normalized := totp.NormalizeCode(code)
		hashed, err := bcrypt.GenerateFromPassword([]byte(normalized), bcrypt.DefaultCost)
		if err != nil {
			_ = tx.Rollback()
			return nil, err
		}
		if _, err := tx.Exec("INSERT INTO user_backup_codes (user_id, code_hash, used) VALUES (?, ?, 0)", userID, string(hashed)); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return codes, nil
}

// VerifyTwoFactorLogin completes Step 2 of login for users with TOTP 2FA enabled.
func VerifyTwoFactorLogin(c *gin.Context) {
	var req struct {
		ChallengeToken string `json:"challenge_token" binding:"required"`
		Code           string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Challenge token and verification code are required"})
		return
	}

	var userID, attempts int
	var expiresAt time.Time
	err := db.DB.QueryRow(
		"SELECT user_id, attempts, expires_at FROM two_factor_challenges WHERE token = ?",
		req.ChallengeToken,
	).Scan(&userID, &attempts, &expiresAt)
	if err == sql.ErrNoRows || time.Now().UTC().After(expiresAt) {
		_, _ = db.DB.Exec("DELETE FROM two_factor_challenges WHERE token = ?", req.ChallengeToken)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Verification session expired. Please sign in again."})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify challenge"})
		return
	}

	if attempts >= maxTwoFactorAttempts {
		_, _ = db.DB.Exec("DELETE FROM two_factor_challenges WHERE token = ?", req.ChallengeToken)
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many failed attempts. Please sign in again."})
		return
	}

	var username, role, secret string
	var enabledInt int
	err = db.DB.QueryRow(
		"SELECT username, role, totp_secret, totp_enabled FROM users WHERE id = ?",
		userID,
	).Scan(&username, &role, &secret, &enabledInt)
	if err != nil || enabledInt != 1 {
		_, _ = db.DB.Exec("DELETE FROM two_factor_challenges WHERE token = ?", req.ChallengeToken)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authentication state"})
		return
	}

	valid := totp.VerifyCode(secret, req.Code, time.Now())
	usedBackup := false
	if !valid {
		if verifyUserBackupCode(userID, req.Code) {
			valid = true
			usedBackup = true
		}
	}

	if !valid {
		nextAttempts := attempts + 1
		if nextAttempts >= maxTwoFactorAttempts {
			_, _ = db.DB.Exec("DELETE FROM two_factor_challenges WHERE token = ?", req.ChallengeToken)
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many invalid codes. Please sign in again."})
			return
		}
		_, _ = db.DB.Exec("UPDATE two_factor_challenges SET attempts = ? WHERE token = ?", nextAttempts, req.ChallengeToken)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":              "Invalid verification code",
			"attempts_remaining": maxTwoFactorAttempts - nextAttempts,
		})
		return
	}

	_, _ = db.DB.Exec("DELETE FROM two_factor_challenges WHERE token = ?", req.ChallengeToken)

	token, err := createSessionForUser(userID, username, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed creating session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":            token,
		"user_id":          userID,
		"username":         username,
		"role":             role,
		"is_sudo":          isSudoAccount(userID, username, role),
		"used_backup_code": usedBackup,
	})
}

// GetTwoFactorStatus reports whether 2FA is active for the currently signed-in user.
func GetTwoFactorStatus(c *gin.Context) {
	userID := c.GetInt("userID")
	var enabledInt int
	if err := db.DB.QueryRow("SELECT totp_enabled FROM users WHERE id = ?", userID).Scan(&enabledInt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load 2FA status"})
		return
	}

	var remaining int
	_ = db.DB.QueryRow("SELECT COUNT(*) FROM user_backup_codes WHERE user_id = ? AND used = 0", userID).Scan(&remaining)

	c.JSON(http.StatusOK, gin.H{
		"enabled":                enabledInt == 1,
		"backup_codes_remaining": remaining,
	})
}

// SetupTwoFactor starts 2FA enrollment by generating a pending TOTP secret & otpauth URI.
// Available to all authenticated users (sudo, admin, guest) after confirming their password.
func SetupTwoFactor(c *gin.Context) {
	userID := c.GetInt("userID")
	username := c.GetString("username")

	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Current password is required"})
		return
	}

	var passwordHash string
	var enabledInt int
	if err := db.DB.QueryRow("SELECT password_hash, totp_enabled FROM users WHERE id = ?", userID).Scan(&passwordHash, &enabledInt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load user"})
		return
	}
	if enabledInt == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Two-factor authentication is already enabled"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Incorrect password"})
		return
	}

	secret, err := totp.GenerateSecret()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate authenticator secret"})
		return
	}

	if _, err := db.DB.Exec("UPDATE users SET totp_pending_secret = ? WHERE id = ?", secret, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store setup secret"})
		return
	}

	uri := totp.ProvisioningURI(twoFactorIssuer, username, secret)
	c.JSON(http.StatusOK, gin.H{
		"secret":      secret,
		"otpauth_url": uri,
		"issuer":      twoFactorIssuer,
		"account":     username,
	})
}

// EnableTwoFactor verifies a live 6-digit code from the user's authenticator app
// before activating 2FA and generating 8 one-time recovery backup codes.
func EnableTwoFactor(c *gin.Context) {
	userID := c.GetInt("userID")

	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "6-digit authenticator code is required"})
		return
	}

	var pendingSecret string
	var enabledInt int
	if err := db.DB.QueryRow("SELECT totp_pending_secret, totp_enabled FROM users WHERE id = ?", userID).Scan(&pendingSecret, &enabledInt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load 2FA setup"})
		return
	}
	if enabledInt == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Two-factor authentication is already enabled"})
		return
	}
	if strings.TrimSpace(pendingSecret) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No pending 2FA setup found. Please start setup again."})
		return
	}

	if !totp.VerifyCode(pendingSecret, req.Code, time.Now()) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid 6-digit code. Make sure your device time is synced and try again."})
		return
	}

	if _, err := db.DB.Exec(
		"UPDATE users SET totp_secret = ?, totp_pending_secret = '', totp_enabled = 1 WHERE id = ?",
		pendingSecret, userID,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to activate 2FA"})
		return
	}

	backupCodes, err := replaceUserBackupCodes(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "2FA enabled, but failed to generate backup codes"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"enabled":      true,
		"backup_codes": backupCodes,
		"message":      "Two-factor authentication enabled successfully",
	})
}

// DisableTwoFactor turns off 2FA for the currently signed-in user after verifying password + 2FA/backup code.
func DisableTwoFactor(c *gin.Context) {
	userID := c.GetInt("userID")

	var req struct {
		Password string `json:"password" binding:"required"`
		Code     string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password and authenticator/backup code are required"})
		return
	}

	var passwordHash, secret string
	var enabledInt int
	if err := db.DB.QueryRow("SELECT password_hash, totp_secret, totp_enabled FROM users WHERE id = ?", userID).Scan(&passwordHash, &secret, &enabledInt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load user"})
		return
	}
	if enabledInt != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Two-factor authentication is not enabled"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Incorrect password"})
		return
	}
	if !totp.VerifyCode(secret, req.Code, time.Now()) && !verifyUserBackupCode(userID, req.Code) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid verification code"})
		return
	}

	_, _ = db.DB.Exec("UPDATE users SET totp_enabled = 0, totp_secret = '', totp_pending_secret = '' WHERE id = ?", userID)
	_, _ = db.DB.Exec("DELETE FROM user_backup_codes WHERE user_id = ?", userID)
	_, _ = db.DB.Exec("DELETE FROM two_factor_challenges WHERE user_id = ?", userID)

	c.JSON(http.StatusOK, gin.H{"enabled": false, "message": "Two-factor authentication disabled"})
}

// RegenerateBackupCodes issues 8 fresh one-time backup codes for the currently signed-in user.
func RegenerateBackupCodes(c *gin.Context) {
	userID := c.GetInt("userID")

	var req struct {
		Password string `json:"password" binding:"required"`
		Code     string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password and 6-digit authenticator code are required"})
		return
	}

	var passwordHash, secret string
	var enabledInt int
	if err := db.DB.QueryRow("SELECT password_hash, totp_secret, totp_enabled FROM users WHERE id = ?", userID).Scan(&passwordHash, &secret, &enabledInt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load user"})
		return
	}
	if enabledInt != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Two-factor authentication is not enabled"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Incorrect password"})
		return
	}
	if !totp.VerifyCode(secret, req.Code, time.Now()) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid 6-digit authenticator code"})
		return
	}

	codes, err := replaceUserBackupCodes(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to regenerate backup codes"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"backup_codes": codes,
		"message":      "New backup codes generated",
	})
}

// AdminResetUserTwoFactor allows Admins (and Sudo for user ID 1) to disable 2FA for a locked-out user.
func AdminResetUserTwoFactor(c *gin.Context) {
	if c.GetString("role") == "guest" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Guests cannot reset 2FA for other users"})
		return
	}

	targetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || targetID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if targetID == 1 && !isSudoContext(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only the Sudo Administrator can reset 2FA on this account"})
		return
	}

	_, err = db.DB.Exec("UPDATE users SET totp_enabled = 0, totp_secret = '', totp_pending_secret = '' WHERE id = ?", targetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reset 2FA"})
		return
	}
	_, _ = db.DB.Exec("DELETE FROM user_backup_codes WHERE user_id = ?", targetID)
	_, _ = db.DB.Exec("DELETE FROM two_factor_challenges WHERE user_id = ?", targetID)

	c.JSON(http.StatusOK, gin.H{"message": "Two-factor authentication has been reset for this user"})
}
