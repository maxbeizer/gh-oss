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

		var err error
		prof.Languages, err = promptList(reader, "Languages (comma-separated)", prof.Languages)
		if err != nil {
			return fmt.Errorf("reading languages: %w", err)
		}

		// Check for language typos and offer corrections.
		if fixes := lang.CheckAll(prof.Languages); len(fixes) > 0 {
			for typo, suggestion := range fixes {
				fmt.Printf("  ⚠ %q isn't a known language. Did you mean %q? [Y/n]: ", typo, suggestion)
				line, err := reader.ReadString('\n')
				if err != nil {
					return fmt.Errorf("reading confirmation: %w", err)
				}
				if ans := strings.TrimSpace(strings.ToLower(line)); ans == "" || ans == "y" || ans == "yes" {
					for i, l := range prof.Languages {
						if l == typo {
							prof.Languages[i] = suggestion
						}
					}
				}
			}
		}
		prof.Labels, err = promptList(reader, "Labels (comma-separated)", prof.Labels)
		if err != nil {
			return fmt.Errorf("reading labels: %w", err)
		}
		prof.Topics, err = promptList(reader, "Topics (comma-separated)", prof.Topics)
		if err != nil {
			return fmt.Errorf("reading topics: %w", err)
		}
		prof.Orgs, err = promptList(reader, "Orgs (comma-separated)", prof.Orgs)
		if err != nil {
			return fmt.Errorf("reading orgs: %w", err)
		}
		prof.Repos, err = promptList(reader, "Repos as owner/repo (comma-separated)", prof.Repos)
		if err != nil {
			return fmt.Errorf("reading repos: %w", err)
		}
		prof.Users, err = promptList(reader, "Users (comma-separated)", prof.Users)
		if err != nil {
			return fmt.Errorf("reading users: %w", err)
		}
		prof.MinStars, err = promptInt(reader, "Minimum stars", prof.MinStars)
		if err != nil {
			return fmt.Errorf("reading minimum stars: %w", err)
		}

		if err := config.SaveProfile(prof); err != nil {
			return err
		}

		fmt.Println("")
		fmt.Println("✓ Profile saved. Run `gh oss find` to start browsing issues.")
		return nil
	},
}

func promptList(reader *bufio.Reader, label string, current []string) ([]string, error) {
	def := strings.Join(current, ", ")
	if def != "" {
		fmt.Printf("%s [%s]: ", label, def)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return current, err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return current, nil
	}
	parts := strings.Split(line, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out, nil
}

func promptInt(reader *bufio.Reader, label string, current int) (int, error) {
	if current > 0 {
		fmt.Printf("%s [%d]: ", label, current)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return current, err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return current, nil
	}
	var n int
	if _, err := fmt.Sscanf(line, "%d", &n); err == nil && n >= 0 {
		return n, nil
	}
	return current, nil
}
