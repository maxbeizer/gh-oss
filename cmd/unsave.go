package cmd

import (
	"errors"
	"fmt"

	"github.com/maxbeizer/gh-oss/internal/config"
	"github.com/spf13/cobra"
)

var unsaveCmd = &cobra.Command{
	Use:   "unsave <issue-url>",
	Short: "Remove a bookmarked issue",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return errors.New("issue URL required")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.RemoveSaved(args[0]); err != nil {
			return err
		}
		fmt.Println("Removed.")
		return nil
	},
}
