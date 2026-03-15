package summary

import (
	"fmt"
	"io"
	"strings"

	"encoding/json"
)

// FormatJSON writes the activities as a JSON array to w.
func FormatJSON(w io.Writer, activities []RepoActivity) error {
	if activities == nil {
		activities = []RepoActivity{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(activities)
}

// FormatTable writes the activities as an aligned table to w.
func FormatTable(w io.Writer, activities []RepoActivity) error {
	// Header
	fmt.Fprintf(w, "%-40s  %-14s  %-12s  %s\n", "REPO", "LAST PUSH", "ACTIVITY", "DESCRIPTION")
	fmt.Fprintln(w, strings.Repeat("─", 100))
	for _, a := range activities {
		desc := a.Description
		if len(desc) > 40 {
			desc = desc[:37] + "..."
		}
		fmt.Fprintf(w, "%-40s  %-14s  %-12s  %s\n", a.Name, a.LastPushDate, a.ActivityType, desc)
	}
	return nil
}

// FormatText writes the activities as human-readable prose to w.
func FormatText(w io.Writer, activities []RepoActivity) error {
	fmt.Fprintf(w, "Recent OSS activity (%d repos)\n", len(activities))
	fmt.Fprintln(w, strings.Repeat("─", 40))
	for _, a := range activities {
		label := activityLabel(a.ActivityType)
		fmt.Fprintf(w, "• %s — %s (pushed %s)\n", a.Name, label, a.LastPushDate)
		if a.Description != "" {
			fmt.Fprintf(w, "  %s\n", a.Description)
		}
		fmt.Fprintf(w, "  %s\n", a.URL)
	}
	return nil
}

func activityLabel(actType string) string {
	switch actType {
	case "new_repo":
		return "new repository"
	case "new_release":
		return "new release"
	case "recent_push":
		return "recent push"
	default:
		return actType
	}
}
