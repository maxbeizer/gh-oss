package cmd

import (
	"github.com/maxbeizer/gh-oss/internal/stats"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show OSS contribution stats",
	RunE: func(cmd *cobra.Command, args []string) error {
		since, _ := cmd.Flags().GetString("since")
		allTime, _ := cmd.Flags().GetBool("all-time")
		if allTime {
			since = ""
		}
		return stats.Run(since)
	},
}

func init() {
	statsCmd.Flags().String("since", "1y", "time window for stats (e.g. 30d, 6m, 1y)")
	statsCmd.Flags().Bool("all-time", false, "include all contributions (no time filter)")
}
