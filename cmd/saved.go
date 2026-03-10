package cmd

import (
	"fmt"

	"github.com/maxbeizer/gh-oss/internal/config"
	"github.com/maxbeizer/gh-oss/internal/tui"
	"github.com/spf13/cobra"
)

var savedCmd = &cobra.Command{
	Use:   "saved",
	Short: "View saved issues",
	RunE: func(cmd *cobra.Command, args []string) error {
		issues, err := config.LoadSaved()
		if err != nil {
			return err
		}
		if len(issues) == 0 {
			fmt.Println("No saved issues yet. Use `gh oss save <url>` or press 's' in the find list.")
			return nil
		}

		return tui.RunSavedList("Saved issues", issues)
	},
}
