package search

import (
	"fmt"
	"strings"

	"github.com/maxbeizer/gh-oss/internal/gh"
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
	Users       []string
}

var defaultLabels = []string{"good first issue", "help wanted"}

func BuildIssueQuery(filters Filters) (string, error) {
	parts := []string{"is:open", "is:issue", "-label:stale", "sort:updated"}

	labels := make([]string, len(filters.Labels))
	copy(labels, filters.Labels)
	if len(labels) == 0 {
		labels = append(labels, defaultLabels...)
	}
	for i, l := range labels {
		labels[i] = strings.ReplaceAll(l, "-", " ")
	}

	f := filters
	f.Labels = labels
	return buildQueryParts(parts, f), nil
}

// BuildIssueQueries returns one query per label so results can be merged.
// GitHub search AND's multiple label: qualifiers, so we split them to get OR semantics.
func BuildIssueQueries(filters Filters) ([]string, error) {
	base := []string{"is:open", "is:issue", "-label:stale", "sort:updated"}

	labels := make([]string, len(filters.Labels))
	copy(labels, filters.Labels)
	if len(labels) == 0 {
		labels = append(labels, defaultLabels...)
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

	if filters.Recent != "" && filters.Recent != "none" {
		cutoff, err := gh.ParseDuration(filters.Recent)
		if err == nil {
			parts = append(parts, fmt.Sprintf("updated:>=%s", cutoff.Format("2006-01-02")))
		}
	}

	for _, org := range filters.Orgs {
		parts = append(parts, fmt.Sprintf("org:%s", org))
	}

	for _, repo := range filters.Repos {
		parts = append(parts, fmt.Sprintf("repo:%s", repo))
	}

	for _, user := range filters.Users {
		parts = append(parts, fmt.Sprintf("user:%s", user))
	}

	return strings.Join(parts, " ")
}


