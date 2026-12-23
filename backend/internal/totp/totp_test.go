package totp

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

func TestRFC6238OfficialTestVectors(t *testing.T) {
	// RFC 6238 Appendix B SHA1 seed: ASCII "12345678901234567890"
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))

	cases := []struct {
		unix int64
		want string // last 6 digits of RFC 6238 8-digit SHA1 test vectors
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
	}

	for _, tc := range cases {
		got, err := GenerateCode(secret, time.Unix(tc.unix, 0).UTC())
		if err != nil {
			t.Fatalf("GenerateCode failed at %d: %v", tc.unix, err)
		}
		if got != tc.want {
			t.Fatalf("at unix=%d: got %s, want %s", tc.unix, got, tc.want)
		}
	}
}

func TestSecretProvisioningAndVerifySkew(t *testing.T) {
	secret, err := GenerateSecret()
	if err != nil {
		t.Fatalf("GenerateSecret failed: %v", err)
	}
	if len(secret) < 26 {
		t.Fatalf("unexpected short secret: %q", secret)
	}

	uri := ProvisioningURI("opennetwork", "admin", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/opennetwork:admin?") || !strings.Contains(uri, "secret="+secret) || !strings.Contains(uri, "issuer=opennetwork") {
		t.Fatalf("unexpected otpauth URI: %s", uri)
	}

	now := time.Unix(1700000000, 0).UTC()
	codeNow, _ := GenerateCode(secret, now)
	codePrev, _ := GenerateCode(secret, now.Add(-30*time.Second))
	codeNext, _ := GenerateCode(secret, now.Add(30*time.Second))
	codeOld, _ := GenerateCode(secret, now.Add(-120*time.Second))

	if !VerifyCode(secret, codeNow, now) {
		t.Fatalf("expected current code %s to verify", codeNow)
	}
	if !VerifyCode(secret, codeNow[:3]+" "+codeNow[3:], now) {
		t.Fatalf("expected formatted code with space to verify")
	}
	if !VerifyCode(secret, codePrev, now) || !VerifyCode(secret, codeNext, now) {
		t.Fatalf("expected ±30s skew codes to verify")
	}
	if VerifyCode(secret, codeOld, now) && codeOld != codeNow && codeOld != codePrev && codeOld != codeNext {
		t.Fatalf("expected expired code %s to be rejected", codeOld)
	}
	if VerifyCode(secret, "abcdef", now) {
		t.Fatalf("expected non-digit code to fail")
	}
}

func TestGenerateBackupCodes(t *testing.T) {
	codes, err := GenerateBackupCodes(8)
	if err != nil {
		t.Fatalf("GenerateBackupCodes failed: %v", err)
	}
	if len(codes) != 8 {
		t.Fatalf("expected 8 codes, got %d", len(codes))
	}
	seen := map[string]bool{}
	for _, c := range codes {
		if len(c) != 9 || c[4] != '-' {
			t.Fatalf("unexpected backup code format: %q", c)
		}
		if seen[c] {
			t.Fatalf("duplicate backup code: %q", c)
		}
		seen[c] = true
	}
}
