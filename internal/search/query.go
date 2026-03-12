package search

import (
	"fmt"
	"strings"
	"time"
)

type Filters struct {
	Languages   []string
	Labels      []string
	Topics      []string
	MinStars    int
	MinStarsRaw string
	Recent      string
	Orgs        []string
	Repos       []string
}

var defaultLabels = []string{"good first issue", "help wanted"}

func BuildIssueQuery(filters Filters) (string, error) {
	parts := []string{"is:open", "is:issue"}

	labels := filters.Labels
	if len(labels) == 0 {
		labels = defaultLabels
	}
	// Normalize common hyphenated label conventions to their GitHub equivalents.
	for i, l := range labels {
		labels[i] = strings.ReplaceAll(l, "-", " ")
	}
	// Store normalized labels back so the caller can iterate them.
	filters.Labels = labels

	return buildQueryParts(parts, filters), nil
}

// BuildIssueQueries returns one query per label so results can be merged.
// GitHub search AND's multiple label: qualifiers, so we split them to get OR semantics.
func BuildIssueQueries(filters Filters) ([]string, error) {
	base := []string{"is:open", "is:issue"}

	labels := filters.Labels
	if len(labels) == 0 {
		labels = defaultLabels
	}
	for i, l := range labels {
		labels[i] = strings.ReplaceAll(l, "-", " ")
	}

	if len(labels) <= 1 {
		f := filters
		f.Labels = labels
		return []string{buildQueryParts(base, f)}, nil
	}

	queries := make([]string, 0, len(labels))
	for _, label := range labels {
		f := filters
		f.Labels = []string{label}
		queries = append(queries, buildQueryParts(base, f))
	}
	return queries, nil
}

func buildQueryParts(base []string, filters Filters) string {
	parts := make([]string, len(base))
	copy(parts, base)

	for _, l := range filters.Labels {
		parts = append(parts, fmt.Sprintf("label:\"%s\"", l))
	}

	for _, lang := range filters.Languages {
		parts = append(parts, fmt.Sprintf("language:%s", lang))
	}

	if filters.MinStarsRaw != "" {
		parts = append(parts, fmt.Sprintf("stars:%s", filters.MinStarsRaw))
	} else if filters.MinStars > 0 {
		parts = append(parts, fmt.Sprintf("stars:>=%d", filters.MinStars))
	}

	if filters.Recent != "" {
		cutoff, err := parseRecent(filters.Recent)
		if err == nil {
			parts = append(parts, fmt.Sprintf("created:>=%s", cutoff.Format("2006-01-02")))
		}
	}

	for _, org := range filters.Orgs {
		parts = append(parts, fmt.Sprintf("org:%s", org))
	}

	for _, repo := range filters.Repos {
		parts = append(parts, fmt.Sprintf("repo:%s", repo))
	}

	return strings.Join(parts, " ")
}

func parseRecent(val string) (time.Time, error) {
	val = strings.TrimSpace(val)
	if strings.HasSuffix(val, "d") {
		days := strings.TrimSuffix(val, "d")
		var n int
		_, err := fmt.Sscanf(days, "%d", &n)
		if err != nil || n <= 0 {
			return time.Time{}, fmt.Errorf("invalid recent value: %s", val)
		}
		return time.Now().AddDate(0, 0, -n), nil
	}
	return time.Time{}, fmt.Errorf("recent must be in days, e.g. 7d")
}
