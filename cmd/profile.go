package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/maxbeizer/gh-oss/internal/config"
	"github.com/spf13/cobra"
)

var (
	profileLang  string
	profileTopic string
	profileLabel string
	profileStars int
	profileOrg   string
	profileRepo  string
	profileUser  string
)

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "View or set default search preferences",
	RunE: func(cmd *cobra.Command, args []string) error {
		anyFlag := profileLang != "" || profileTopic != "" || profileLabel != "" || profileStars != 0 || profileOrg != "" || profileRepo != "" || profileUser != ""
		if !anyFlag {
			prof, err := config.LoadProfile()
			if err != nil || prof == nil {
				fmt.Println("No profile set. Use --lang, --topic, --label, --stars, --org, --repo, or --user to create one.")
				return nil
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(prof)
		}

		prof := &config.Profile{}
		if existing, err := config.LoadProfile(); err == nil && existing != nil {
			prof = existing
		}
		if profileLang != "" {
			prof.Languages = splitCSV(profileLang)
		}
		if profileTopic != "" {
			prof.Topics = splitCSV(profileTopic)
		}
		if profileLabel != "" {
			prof.Labels = splitCSV(profileLabel)
		}
		if profileStars != 0 {
			if profileStars < 0 {
				return fmt.Errorf("--stars must be non-negative, got %d", profileStars)
			}
			prof.MinStars = profileStars
		}
		if profileOrg != "" {
			prof.Orgs = splitCSV(profileOrg)
		}
		if profileRepo != "" {
			prof.Repos = splitCSV(profileRepo)
		}
		if profileUser != "" {
			prof.Users = splitCSV(profileUser)
		}

		if err := config.SaveProfile(prof); err != nil {
			return err
		}
		fmt.Println("Profile saved.")
		return nil
	},
}

func init() {
	profileCmd.Flags().StringVar(&profileLang, "lang", "", "Default languages (comma-separated)")
	profileCmd.Flags().StringVar(&profileTopic, "topic", "", "Default topics (comma-separated)")
	profileCmd.Flags().StringVar(&profileLabel, "label", "", "Default labels (comma-separated)")
	profileCmd.Flags().IntVar(&profileStars, "stars", 0, "Default minimum stars")
	profileCmd.Flags().StringVar(&profileOrg, "org", "", "Default orgs (comma-separated)")
	profileCmd.Flags().StringVar(&profileRepo, "repo", "", "Default repos as owner/repo (comma-separated)")
	profileCmd.Flags().StringVar(&profileUser, "user", "", "Default users (comma-separated)")
}
