package summary

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseSince(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		check   func(t *testing.T, got time.Time)
	}{
		{
			name:  "7 days",
			input: "7d",
			check: func(t *testing.T, got time.Time) {
				expected := time.Now().AddDate(0, 0, -7)
				if diff := expected.Sub(got); diff < -time.Second || diff > time.Second {
					t.Errorf("expected ~%v, got %v", expected, got)
				}
			},
		},
		{
			name:  "2 weeks",
			input: "2w",
			check: func(t *testing.T, got time.Time) {
				expected := time.Now().AddDate(0, 0, -14)
				if diff := expected.Sub(got); diff < -time.Second || diff > time.Second {
					t.Errorf("expected ~%v, got %v", expected, got)
				}
			},
		},
		{
			name:  "1 month",
			input: "1m",
			check: func(t *testing.T, got time.Time) {
				expected := time.Now().AddDate(0, -1, 0)
				if diff := expected.Sub(got); diff < -time.Second || diff > time.Second {
					t.Errorf("expected ~%v, got %v", expected, got)
				}
			},
		},
		{
			name:  "1 year",
			input: "1y",
			check: func(t *testing.T, got time.Time) {
				expected := time.Now().AddDate(-1, 0, 0)
				if diff := expected.Sub(got); diff < -time.Second || diff > time.Second {
					t.Errorf("expected ~%v, got %v", expected, got)
				}
			},
		},
		{name: "too short", input: "7", wantErr: true},
		{name: "invalid unit", input: "7x", wantErr: true},
		{name: "zero value", input: "0d", wantErr: true},
		{name: "negative", input: "-1d", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSince(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSince(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}

func TestClassifyRepo(t *testing.T) {
	now := time.Now()
	cutoff := now.AddDate(0, 0, -7)

	tests := []struct {
		name      string
		createdAt string
		want      string
	}{
		{
			name:      "new repo created within window",
			createdAt: now.AddDate(0, 0, -2).Format(time.RFC3339),
			want:      "new_repo",
		},
		{
			name:      "old repo defaults to recent_push",
			createdAt: now.AddDate(0, -6, 0).Format(time.RFC3339),
			want:      "recent_push",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use a non-existent repo so release check fails gracefully.
			got := ClassifyRepo(tt.createdAt, "nonexistent/repo-xyz-test", cutoff)
			if got != tt.want {
				t.Errorf("ClassifyRepo() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatJSON(t *testing.T) {
	activities := []RepoActivity{
		{
			Name:         "user/repo1",
			Description:  "A test repo",
			URL:          "https://github.com/user/repo1",
			LastPushDate: "2026-03-10",
			ActivityType: "recent_push",
		},
	}

	var buf bytes.Buffer
	if err := FormatJSON(&buf, activities); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, `"name": "user/repo1"`) {
		t.Errorf("JSON output missing repo name, got: %s", out)
	}
	if !strings.Contains(out, `"activity_type": "recent_push"`) {
		t.Errorf("JSON output missing activity type, got: %s", out)
	}
}

func TestFormatTable(t *testing.T) {
	activities := []RepoActivity{
		{
			Name:         "user/repo1",
			Description:  "A test repo",
			URL:          "https://github.com/user/repo1",
			LastPushDate: "2026-03-10",
			ActivityType: "new_repo",
		},
	}

	var buf bytes.Buffer
	if err := FormatTable(&buf, activities); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "REPO") {
		t.Errorf("table output missing header, got: %s", out)
	}
	if !strings.Contains(out, "user/repo1") {
		t.Errorf("table output missing repo name, got: %s", out)
	}
}

func TestFormatText(t *testing.T) {
	activities := []RepoActivity{
		{
			Name:         "user/repo1",
			Description:  "A test repo",
			URL:          "https://github.com/user/repo1",
			LastPushDate: "2026-03-10",
			ActivityType: "new_release",
		},
	}

	var buf bytes.Buffer
	if err := FormatText(&buf, activities); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "new release") {
		t.Errorf("text output missing activity label, got: %s", out)
	}
	if !strings.Contains(out, "user/repo1") {
		t.Errorf("text output missing repo name, got: %s", out)
	}
}

func TestFormatTableLongDescription(t *testing.T) {
	activities := []RepoActivity{
		{
			Name:         "user/repo1",
			Description:  "This is a very long description that should be truncated in the table output",
			URL:          "https://github.com/user/repo1",
			LastPushDate: "2026-03-10",
			ActivityType: "recent_push",
		},
	}

	var buf bytes.Buffer
	if err := FormatTable(&buf, activities); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "...") {
		t.Errorf("expected truncated description with '...', got: %s", out)
	}
}

func TestFormatJSONEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := FormatJSON(&buf, nil); err != nil {
		t.Fatal(err)
	}
	out := strings.TrimSpace(buf.String())
	if out != "[]" {
		t.Errorf("expected empty JSON array, got: %s", out)
	}
}
