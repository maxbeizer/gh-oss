package gh

import (
	"testing"
	"time"
)

func TestParseDuration(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		years   int
		months  int
		days    int
		wantErr bool
	}{
		{"30 days", "30d", 0, 0, -30, false},
		{"1 day", "1d", 0, 0, -1, false},
		{"6 months", "6m", 0, -6, 0, false},
		{"1 year", "1y", -1, 0, 0, false},
		{"empty string", "", 0, 0, 0, true},
		{"only unit", "d", 0, 0, 0, true},
		{"zero days", "0d", 0, 0, 0, true},
		{"negative", "-5d", 0, 0, 0, true},
		{"unknown unit", "5x", 0, 0, 0, true},
		{"all letters", "abcd", 0, 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := time.Now()
			got, err := ParseDuration(tt.input)
			after := time.Now()
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseDuration(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			wantLow := before.AddDate(tt.years, tt.months, tt.days)
			wantHigh := after.AddDate(tt.years, tt.months, tt.days)
			tolerance := 2 * time.Second
			if got.Before(wantLow.Add(-tolerance)) || got.After(wantHigh.Add(tolerance)) {
				t.Errorf("ParseDuration(%q) = %v, want between %v and %v",
					tt.input, got, wantLow, wantHigh)
			}
		})
	}
}
