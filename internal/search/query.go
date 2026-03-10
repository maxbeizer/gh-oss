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

var defaultLabels = []string{"good-first-issue", "help-wanted"}

func BuildIssueQuery(filters Filters) (string, error) {
	parts := []string{"is:open", "is:issue"}

	labels := filters.Labels
	if len(labels) == 0 {
		labels = defaultLabels
	}
	if len(labels) == 1 {
		parts = append(parts, fmt.Sprintf("label:\"%s\"", labels[0]))
	} else if len(labels) > 1 {
		labelParts := make([]string, 0, len(labels))
		for _, l := range labels {
			labelParts = append(labelParts, fmt.Sprintf("label:\"%s\"", l))
		}
		parts = append(parts, "("+strings.Join(labelParts, " OR ")+")")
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
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("created:>=%s", cutoff.Format("2006-01-02")))
	}

	for _, org := range filters.Orgs {
		parts = append(parts, fmt.Sprintf("org:%s", org))
	}

	if len(filters.Repos) == 1 {
		parts = append(parts, fmt.Sprintf("repo:%s", filters.Repos[0]))
	} else if len(filters.Repos) > 1 {
		repoParts := make([]string, 0, len(filters.Repos))
		for _, repo := range filters.Repos {
			repoParts = append(repoParts, fmt.Sprintf("repo:%s", repo))
		}
		parts = append(parts, "("+strings.Join(repoParts, " OR ")+")")
	}

	return strings.Join(parts, " "), nil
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
