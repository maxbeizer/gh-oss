package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/maxbeizer/gh-oss/internal/config"
	"github.com/maxbeizer/gh-oss/internal/lang"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Set up your search profile interactively",
	RunE: func(cmd *cobra.Command, args []string) error {
		prof := &config.Profile{}
		if existing, err := config.LoadProfile(); err == nil && existing != nil {
			prof = existing
		}

		reader := bufio.NewReader(os.Stdin)

		prof.Languages = promptList(reader, "Languages (comma-separated)", prof.Languages)

		// Check for language typos and offer corrections.
		if fixes := lang.CheckAll(prof.Languages); len(fixes) > 0 {
			for typo, suggestion := range fixes {
				fmt.Printf("  ⚠ %q isn't a known language. Did you mean %q? [Y/n]: ", typo, suggestion)
				line, _ := reader.ReadString('\n')
				if ans := strings.TrimSpace(strings.ToLower(line)); ans == "" || ans == "y" || ans == "yes" {
					for i, l := range prof.Languages {
						if l == typo {
							prof.Languages[i] = suggestion
						}
					}
				}
			}
		}
		prof.Labels = promptList(reader, "Labels (comma-separated)", prof.Labels)
		prof.Topics = promptList(reader, "Topics (comma-separated)", prof.Topics)
		prof.Orgs = promptList(reader, "Orgs (comma-separated)", prof.Orgs)
		prof.MinStars = promptInt(reader, "Minimum stars", prof.MinStars)

		if err := config.SaveProfile(prof); err != nil {
			return err
		}

		fmt.Println("")
		fmt.Println("✓ Profile saved. Run `gh oss find` to start browsing issues.")
		return nil
	},
}

func promptList(reader *bufio.Reader, label string, current []string) []string {
	def := strings.Join(current, ", ")
	if def != "" {
		fmt.Printf("%s [%s]: ", label, def)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return current
	}
	parts := strings.Split(line, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func promptInt(reader *bufio.Reader, label string, current int) int {
	if current > 0 {
		fmt.Printf("%s [%d]: ", label, current)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return current
	}
	var n int
	if _, err := fmt.Sscanf(line, "%d", &n); err == nil && n >= 0 {
		return n
	}
	return current
}
