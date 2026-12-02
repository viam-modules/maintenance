package maintenance

import (
	"strings"
	"testing"
	"time"
)

func TestConfigValidate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr string
	}{
		{"missing start_time", Config{EndTime: "17:00"}, "start_time"},
		{"missing end_time", Config{StartTime: "08:00"}, "end_time"},
		{"invalid start_time format", Config{StartTime: "8am", EndTime: "17:00"}, "start_time"},
		{"invalid end_time format", Config{StartTime: "08:00", EndTime: "25:00"}, "end_time"},
		{"invalid timezone", Config{StartTime: "08:00", EndTime: "17:00", Timezone: "Not/A_Zone"}, "timezone"},
		{"valid without timezone", Config{StartTime: "08:00", EndTime: "17:00"}, ""},
		{"valid with timezone", Config{StartTime: "22:00", EndTime: "06:00", Timezone: "America/New_York"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := tc.cfg.Validate("components.0")
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestIsAllowedAt(t *testing.T) {
	utc := time.UTC
	at := func(hour, min int) time.Time {
		return time.Date(2026, 6, 15, hour, min, 0, 0, utc)
	}

	cases := []struct {
		name string
		cfg  Config
		now  time.Time
		want bool
	}{
		{"same-day window, inside", Config{StartTime: "08:00", EndTime: "17:00"}, at(12, 0), true},
		{"same-day window, exactly at start", Config{StartTime: "08:00", EndTime: "17:00"}, at(8, 0), true},
		{"same-day window, exactly at end is outside", Config{StartTime: "08:00", EndTime: "17:00"}, at(17, 0), false},
		{"same-day window, before start", Config{StartTime: "08:00", EndTime: "17:00"}, at(7, 59), false},
		{"same-day window, after end", Config{StartTime: "08:00", EndTime: "17:00"}, at(17, 1), false},
		{"overnight window, inside after start", Config{StartTime: "22:00", EndTime: "06:00"}, at(23, 30), true},
		{"overnight window, inside before end", Config{StartTime: "22:00", EndTime: "06:00"}, at(1, 0), true},
		{"overnight window, outside midday", Config{StartTime: "22:00", EndTime: "06:00"}, at(12, 0), false},
		{"overnight window, exactly at end is outside", Config{StartTime: "22:00", EndTime: "06:00"}, at(6, 0), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			allowed, _, _, _, err := isAllowedAt(tc.now, &tc.cfg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if allowed != tc.want {
				t.Fatalf("got allowed=%v, want %v", allowed, tc.want)
			}
		})
	}
}

func TestIsAllowedAtResolvesTimezone(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("tzdata not available")
	}
	cfg := &Config{StartTime: "08:00", EndTime: "17:00", Timezone: "America/New_York"}
	// 13:00 UTC is 09:00 NY in June (EDT) — inside the window.
	allowed, _, _, _, err := isAllowedAt(time.Date(2026, 6, 15, 13, 0, 0, 0, time.UTC), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !allowed {
		t.Fatalf("expected allowed=true when 13:00 UTC falls in 08:00-17:00 %s", ny)
	}
	// 02:00 UTC is 22:00 NY the previous day — outside the window.
	allowed, _, _, _, err = isAllowedAt(time.Date(2026, 6, 15, 2, 0, 0, 0, time.UTC), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatalf("expected allowed=false when 02:00 UTC falls outside 08:00-17:00 %s", ny)
	}
}

func TestIsAllowedAtRejectsBadTimes(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	if _, _, _, _, err := isAllowedAt(now, &Config{StartTime: "nope", EndTime: "17:00"}); err == nil {
		t.Fatal("expected error for invalid start_time")
	}
	if _, _, _, _, err := isAllowedAt(now, &Config{StartTime: "08:00", EndTime: "nope"}); err == nil {
		t.Fatal("expected error for invalid end_time")
	}
}
