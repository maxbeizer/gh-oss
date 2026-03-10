package cmd

import (
	"github.com/maxbeizer/gh-oss/internal/stats"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show OSS contribution stats",
	RunE: func(cmd *cobra.Command, args []string) error {
		return stats.Run()
	},
}
