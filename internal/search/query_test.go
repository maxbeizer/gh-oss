package search

import (
	"strings"
	"testing"
	"time"
)

func TestBuildIssueQuery(t *testing.T) {
	tests := []struct {
		name     string
		filters  Filters
		wantSubs []string // substrings that must appear
		wantNot  []string // substrings that must NOT appear
	}{
		{
			name:    "empty filters uses default labels",
			filters: Filters{},
			wantSubs: []string{
				"is:open", "is:issue",
				`label:"good first issue"`,
				`label:"help wanted"`,
			},
		},
		{
			name:    "custom labels override defaults",
			filters: Filters{Labels: []string{"bug"}},
			wantSubs: []string{`label:"bug"`},
			wantNot:  []string{`label:"good first issue"`, `label:"help wanted"`},
		},
		{
			name:    "hyphens normalized to spaces in labels",
			filters: Filters{Labels: []string{"good-first-issue"}},
			wantSubs: []string{`label:"good first issue"`},
			wantNot:  []string{"good-first-issue"},
		},
		{
			name:    "language qualifier",
			filters: Filters{Languages: []string{"go", "rust"}},
			wantSubs: []string{"language:go", "language:rust"},
		},
		{
			name:    "MinStars qualifier",
			filters: Filters{MinStars: 100},
			wantSubs: []string{"stars:>=100"},
		},
		{
			name:    "MinStarsRaw takes precedence over MinStars",
			filters: Filters{MinStars: 50, MinStarsRaw: ">200"},
			wantSubs: []string{"stars:>200"},
			wantNot:  []string{"stars:>=50"},
		},
		{
			name:    "org qualifier",
			filters: Filters{Orgs: []string{"github"}},
			wantSubs: []string{"org:github"},
		},
		{
			name:    "repo qualifier",
			filters: Filters{Repos: []string{"cli/cli"}},
			wantSubs: []string{"repo:cli/cli"},
		},
		{
			name: "all qualifiers combined",
			filters: Filters{
				Labels:    []string{"enhancement"},
				Languages: []string{"python"},
				MinStars:  10,
				Orgs:      []string{"org1"},
				Repos:     []string{"org1/repo1"},
			},
			wantSubs: []string{
				"is:open", "is:issue",
				`label:"enhancement"`,
				"language:python",
				"stars:>=10",
				"org:org1",
				"repo:org1/repo1",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BuildIssueQuery(tt.filters)
			if err != nil {
				t.Fatalf("BuildIssueQuery() unexpected error: %v", err)
			}
			for _, sub := range tt.wantSubs {
				if !strings.Contains(got, sub) {
					t.Errorf("query %q missing expected substring %q", got, sub)
				}
			}
			for _, sub := range tt.wantNot {
				if strings.Contains(got, sub) {
					t.Errorf("query %q should not contain %q", got, sub)
				}
			}
		})
	}
}

func TestBuildIssueQuery_DoesNotMutateFilters(t *testing.T) {
	original := Filters{Labels: []string{"good-first-issue"}}
	labelsBefore := make([]string, len(original.Labels))
	copy(labelsBefore, original.Labels)

	_, err := BuildIssueQuery(original)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(original.Labels) != len(labelsBefore) {
		t.Fatalf("Labels slice length changed: got %d, want %d", len(original.Labels), len(labelsBefore))
	}
	for i, l := range original.Labels {
		if l != labelsBefore[i] {
			t.Errorf("Labels[%d] mutated: got %q, want %q", i, l, labelsBefore[i])
		}
	}
}

func TestBuildIssueQueries(t *testing.T) {
	tests := []struct {
		name      string
		filters   Filters
		wantCount int
		wantSubs  [][]string // per-query expected substrings
	}{
		{
			name:      "no labels returns one query with defaults",
			filters:   Filters{},
			wantCount: 2, // one per default label
			wantSubs: [][]string{
				{`label:"good first issue"`},
				{`label:"help wanted"`},
			},
		},
		{
			name:      "single label returns one query",
			filters:   Filters{Labels: []string{"bug"}},
			wantCount: 1,
			wantSubs:  [][]string{{`label:"bug"`}},
		},
		{
			name:      "multiple labels returns one query per label",
			filters:   Filters{Labels: []string{"bug", "feature"}},
			wantCount: 2,
			wantSubs: [][]string{
				{`label:"bug"`},
				{`label:"feature"`},
			},
		},
		{
			name:      "labels with hyphens are normalized",
			filters:   Filters{Labels: []string{"good-first-issue", "help-wanted"}},
			wantCount: 2,
			wantSubs: [][]string{
				{`label:"good first issue"`},
				{`label:"help wanted"`},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BuildIssueQueries(tt.filters)
			if err != nil {
				t.Fatalf("BuildIssueQueries() unexpected error: %v", err)
			}
			if len(got) != tt.wantCount {
				t.Fatalf("got %d queries, want %d: %v", len(got), tt.wantCount, got)
			}
			for i, subs := range tt.wantSubs {
				for _, sub := range subs {
					if !strings.Contains(got[i], sub) {
						t.Errorf("query[%d] %q missing expected substring %q", i, got[i], sub)
					}
				}
			}
		})
	}
}

func TestParseRecent(t *testing.T) {
	tests := []struct {
		name    string
		val     string
		wantErr bool
		wantAge int // expected days ago (approximate)
	}{
		{"7 days", "7d", false, 7},
		{"1 day", "1d", false, 1},
		{"30 days", "30d", false, 30},
		{"zero days", "0d", true, 0},
		{"negative days", "-5d", true, 0},
		{"no suffix", "7", true, 0},
		{"wrong suffix", "7w", true, 0},
		{"empty string", "", true, 0},
		{"whitespace padded", " 7d ", false, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRecent(tt.val)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseRecent(%q) error = %v, wantErr %v", tt.val, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			expected := time.Now().AddDate(0, 0, -tt.wantAge)
			diff := got.Sub(expected)
			if diff < 0 {
				diff = -diff
			}
			if diff > 2*time.Second {
				t.Errorf("parseRecent(%q) = %v, want ~%v (diff %v)", tt.val, got, expected, diff)
			}
		})
	}
}

func TestBuildQueryParts(t *testing.T) {
	tests := []struct {
		name     string
		base     []string
		filters  Filters
		wantSubs []string
		wantNot  []string
	}{
		{
			name:     "MinStarsRaw preferred over MinStars",
			base:     []string{"is:open"},
			filters:  Filters{MinStarsRaw: ">=500", MinStars: 100},
			wantSubs: []string{"stars:>=500"},
			wantNot:  []string{"stars:>=100"},
		},
		{
			name:     "MinStars used when MinStarsRaw empty",
			base:     []string{"is:open"},
			filters:  Filters{MinStars: 42},
			wantSubs: []string{"stars:>=42"},
		},
		{
			name:     "no stars when both zero/empty",
			base:     []string{"is:open"},
			filters:  Filters{},
			wantNot:  []string{"stars:"},
		},
		{
			name:     "recent adds created qualifier",
			base:     []string{"is:open"},
			filters:  Filters{Recent: "3d"},
			wantSubs: []string{"created:>="},
		},
		{
			name:     "invalid recent is silently ignored",
			base:     []string{"is:open"},
			filters:  Filters{Recent: "bad"},
			wantNot:  []string{"created:"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildQueryParts(tt.base, tt.filters)
			for _, sub := range tt.wantSubs {
				if !strings.Contains(got, sub) {
					t.Errorf("buildQueryParts() = %q, missing %q", got, sub)
				}
			}
			for _, sub := range tt.wantNot {
				if strings.Contains(got, sub) {
					t.Errorf("buildQueryParts() = %q, should not contain %q", got, sub)
				}
			}
		})
	}
}
