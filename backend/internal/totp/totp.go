package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	PeriodSeconds = 30
	Digits        = 6
	SecretBytes   = 20 // 160-bit secret (RFC 4226 / RFC 6238 standard)
)

var base32NoPad = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateSecret creates a cryptographically random Base32-encoded TOTP secret.
func GenerateSecret() (string, error) {
	buf := make([]byte, SecretBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base32NoPad.EncodeToString(buf), nil
}

// ProvisioningURI returns an otpauth:// URI compatible with Google Authenticator and all RFC 6238 TOTP apps.
func ProvisioningURI(issuer, accountName, secret string) string {
	label := url.PathEscape(issuer + ":" + accountName)
	q := url.Values{}
	q.Set("secret", strings.ToUpper(strings.TrimSpace(secret)))
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", fmt.Sprintf("%d", Digits))
	q.Set("period", fmt.Sprintf("%d", PeriodSeconds))
	return fmt.Sprintf("otpauth://totp/%s?%s", label, q.Encode())
}

// GenerateCode computes the 6-digit RFC 6238 TOTP code for secret at time t.
func GenerateCode(secret string, t time.Time) (string, error) {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32NoPad.DecodeString(clean)
	if err != nil {
		// Fall back to padded decoding if needed
		key, err = base32.StdEncoding.DecodeString(clean)
		if err != nil {
			return "", fmt.Errorf("invalid base32 secret: %w", err)
		}
	}

	counter := uint64(t.UTC().Unix() / PeriodSeconds)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)

	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])

	otp := binCode % 1000000
	return fmt.Sprintf("%06d", otp), nil
}

// VerifyCode validates a 6-digit TOTP code allowing ±1 time step (30s) clock skew.
func VerifyCode(secret, code string, now time.Time) bool {
	if strings.TrimSpace(secret) == "" {
		return false
	}
	normalized := NormalizeCode(code)
	if len(normalized) != Digits {
		return false
	}
	for _, skew := range []time.Duration{-PeriodSeconds * time.Second, 0, PeriodSeconds * time.Second} {
		expected, err := GenerateCode(secret, now.Add(skew))
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(normalized), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}

// NormalizeCode strips spaces and hyphens and uppercases user-entered TOTP or backup codes.
func NormalizeCode(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	return strings.ToUpper(s)
}

const backupAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789" // unambiguous characters (no 0/O/1/I/L)

// GenerateBackupCodes generates count human-readable one-time recovery codes (XXXX-XXXX).
func GenerateBackupCodes(count int) ([]string, error) {
	if count <= 0 {
		count = 8
	}
	codes := make([]string, 0, count)
	buf := make([]byte, 8)
	for i := 0; i < count; i++ {
		if _, err := rand.Read(buf); err != nil {
			return nil, err
		}
		var b strings.Builder
		for j := 0; j < 8; j++ {
			if j == 4 {
				b.WriteByte('-')
			}
			b.WriteByte(backupAlphabet[int(buf[j])%len(backupAlphabet)])
		}
		codes = append(codes, b.String())
	}
	return codes, nil
}
