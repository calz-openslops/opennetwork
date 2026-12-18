package api

import (
	"testing"
	"time"
)

func TestParseFlexibleDuration(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
		ok   bool
	}{
		{"5m", 5 * time.Minute, true},
		{"30m", 30 * time.Minute, true},
		{"1h", time.Hour, true},
		{"6h", 6 * time.Hour, true},
		{"24h", 24 * time.Hour, true},
		{"7d", 7 * 24 * time.Hour, true},
		{"30d", 30 * 24 * time.Hour, true},
		{"0d", 0, false},
		{"invalid", 0, false},
	}

	for _, tc := range cases {
		got, ok := parseFlexibleDuration(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("parseFlexibleDuration(%q) = (%v, %v), want (%v, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNormalizeTimestampString(t *testing.T) {
	cases := map[string]string{
		"2026-12-18 15:00:00":             "2026-12-18T15:00:00Z",
		"2026-12-18 15:00:00.123456+00:00": "2026-12-18T15:00:00Z",
		"2026-12-18T15:00:00Z":            "2026-12-18T15:00:00Z",
		"2026-12-18 22:00:00+07:00":       "2026-12-18T15:00:00Z",
	}
	for in, want := range cases {
		if got := normalizeTimestampString(in); got != want {
			t.Errorf("normalizeTimestampString(%q) = %q, want %q", in, got, want)
		}
	}
}
