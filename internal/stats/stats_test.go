package stats

import (
	"testing"
	"time"
)

func TestParseSince(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		years   int
		months  int
		days    int
		wantErr bool
	}{
		{"30 days", "30d", 0, 0, -30, false},
		{"6 months", "6m", 0, -6, 0, false},
		{"1 year", "1y", -1, 0, 0, false},
		{"1 day", "1d", 0, 0, -1, false},
		{"empty string", "", 0, 0, 0, true},
		{"only unit", "d", 0, 0, 0, true},
		{"zero days", "0d", 0, 0, 0, true},
		{"negative number", "-5d", 0, 0, 0, true},
		{"unknown unit", "5x", 0, 0, 0, true},
		{"all letters", "abcd", 0, 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := time.Now()
			got, err := parseSince(tt.input)
			after := time.Now()

			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseSince(%q) expected error, got %v", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseSince(%q) unexpected error: %v", tt.input, err)
			}

			// parseSince uses AddDate, so compute expected bounds the same way.
			wantLow := before.AddDate(tt.years, tt.months, tt.days)
			wantHigh := after.AddDate(tt.years, tt.months, tt.days)

			tolerance := 2 * time.Second
			if got.Before(wantLow.Add(-tolerance)) || got.After(wantHigh.Add(tolerance)) {
				t.Errorf("parseSince(%q) = %v, want between %v and %v (±%v)",
					tt.input, got, wantLow, wantHigh, tolerance)
			}
		})
	}
}

func TestRepoFromURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"standard API URL", "https://api.github.com/repos/owner/repo", "owner/repo"},
		{"org and name", "https://api.github.com/repos/org/name", "org/name"},
		{"no repos prefix", "no-repos-prefix", "no-repos-prefix"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := repoFromURL(tt.input)
			if got != tt.want {
				t.Errorf("repoFromURL(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
