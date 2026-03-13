package gh

import (
	"errors"
	"fmt"
	"time"
)

// ParseDuration converts a shorthand like "30d", "6m", or "1y" into a
// time.Time that many days/months/years in the past.
func ParseDuration(s string) (time.Time, error) {
	if len(s) < 2 {
		return time.Time{}, errors.New("too short")
	}
	numStr := s[:len(s)-1]
	unit := s[len(s)-1]
	var n int
	if _, err := fmt.Sscanf(numStr, "%d", &n); err != nil || n <= 0 {
		return time.Time{}, fmt.Errorf("invalid number %q", numStr)
	}
	now := time.Now()
	switch unit {
	case 'd':
		return now.AddDate(0, 0, -n), nil
	case 'm':
		return now.AddDate(0, -n, 0), nil
	case 'y':
		return now.AddDate(-n, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("unknown unit %q (use d, m, or y)", string(unit))
	}
}
