package cmd

import (
	"fmt"
	"strings"

	"github.com/maxbeizer/gh-oss/internal/config"
	"github.com/maxbeizer/gh-oss/internal/lang"
	"github.com/maxbeizer/gh-oss/internal/search"
	"github.com/maxbeizer/gh-oss/internal/tui"
	"github.com/spf13/cobra"
)

var (
	findLang   string
	findLabel  string
	findStars  string
	findRecent string
	findTopic  string
	findOrg    string
	findRepo   string
	findUser   string
)

var findCmd = &cobra.Command{
	Use:   "find",
	Short: "Find open source issues",
	RunE: func(cmd *cobra.Command, args []string) error {
		filters := search.Filters{}
		anyFlag := findLang != "" || findLabel != "" || findStars != "" || findRecent != "" || findTopic != "" || findOrg != "" || findRepo != "" || findUser != ""
		if !anyFlag {
			if prof, err := config.LoadProfile(); err == nil && prof != nil {
				filters.Languages = prof.Languages
				filters.Topics = prof.Topics
				filters.Labels = prof.Labels
				filters.MinStars = prof.MinStars
				filters.Orgs = prof.Orgs
				filters.Repos = prof.Repos
				filters.Users = prof.Users
			}
		}

		if findLang != "" {
			filters.Languages = splitCSV(findLang)
		}
		if findLabel != "" {
			filters.Labels = splitCSV(findLabel)
		}
		if findStars != "" {
			filters.MinStarsRaw = findStars
		}
		if findRecent != "" {
			filters.Recent = findRecent
		}
		// Default to filtering issues updated in the last year.
		if filters.Recent == "" {
			filters.Recent = "1y"
		}
		if findTopic != "" {
			filters.Topics = splitCSV(findTopic)
		}
		if findOrg != "" {
			filters.Orgs = splitCSV(findOrg)
		}
		if findRepo != "" {
			filters.Repos = splitCSV(findRepo)
		}
		if findUser != "" {
			filters.Users = splitCSV(findUser)
		}

		client := search.NewClient()
		issues, err := client.SearchIssues(filters)
		if err != nil {
			return err
		}
		if len(issues) == 0 {
			fmt.Println("No issues found. Try adjusting filters.")
			if fixes := lang.CheckAll(filters.Languages); len(fixes) > 0 {
				for typo, suggestion := range fixes {
					fmt.Printf("  hint: %q isn't a known language — did you mean %q?\n", typo, suggestion)
				}
				fmt.Println("  Run `gh oss init` to fix your profile.")
			}
			return nil
		}

		return tui.RunIssueList("Find OSS issues", issues)
	},
}

func splitCSV(val string) []string {
	parts := strings.Split(val, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func init() {
	findCmd.Flags().StringVar(&findLang, "lang", "", "Language filter (comma-separated)")
	findCmd.Flags().StringVar(&findLabel, "label", "", "Label filter (comma-separated)")
	findCmd.Flags().StringVar(&findStars, "stars", "", "Stars filter (e.g. >100)")
	findCmd.Flags().StringVar(&findRecent, "recent", "", `Only show issues updated within this window (e.g. 7d, 6m, 1y); defaults to 1y; use "none" to disable`)
	findCmd.Flags().StringVar(&findTopic, "topic", "", "Repo topic filter (comma-separated)")
	findCmd.Flags().StringVar(&findOrg, "org", "", "Organization filter (comma-separated)")
	findCmd.Flags().StringVar(&findRepo, "repo", "", "Repository filter as owner/repo (comma-separated)")
	findCmd.Flags().StringVar(&findUser, "user", "", "User filter (comma-separated)")
}
