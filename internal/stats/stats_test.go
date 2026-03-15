package stats

import (
	"testing"
)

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
