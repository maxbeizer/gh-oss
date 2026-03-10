package cmd

import (
	"errors"
	"fmt"

	"github.com/maxbeizer/gh-oss/internal/config"
	"github.com/maxbeizer/gh-oss/internal/search"
	"github.com/spf13/cobra"
)

var saveCmd = &cobra.Command{
	Use:   "save <issue-url>",
	Short: "Bookmark an issue",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return errors.New("issue URL required")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		issue, err := search.FetchIssueByURL(args[0])
		if err != nil {
			return err
		}
		if err := config.AddSaved(issue); err != nil {
			return err
		}
		fmt.Println("Saved.")
		return nil
	},
}
