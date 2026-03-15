package cmd

import (
	"github.com/maxbeizer/gh-oss/internal/summary"
	"github.com/spf13/cobra"
)

var (
	summarySince        string
	summaryUser         string
	summaryFormat       string
	summaryIncludeForks bool
	summaryQuiet        bool
)

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Summarize your recent public OSS activity",
	Long: `Fetch recent public, non-fork OSS activity and output structured data.

The default timeframe is 7 days. Use --since to change it (e.g. 30d, 2w, 6m).
Output is JSON by default; use --format for table or text.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return summary.Run(summary.Options{
			Since:        summarySince,
			User:         summaryUser,
			Format:       summaryFormat,
			IncludeForks: summaryIncludeForks,
			Quiet:        summaryQuiet,
		})
	},
}

func init() {
	summaryCmd.Flags().StringVar(&summarySince, "since", "7d", "Timeframe for recent activity (e.g. 7d, 2w, 1m)")
	summaryCmd.Flags().StringVar(&summaryUser, "user", "", "GitHub username to query (default: authenticated user)")
	summaryCmd.Flags().StringVar(&summaryFormat, "format", "json", "Output format (json, table, text)")
	summaryCmd.Flags().BoolVar(&summaryIncludeForks, "include-forks", false, "Include forked repositories")
	summaryCmd.Flags().BoolVarP(&summaryQuiet, "quiet", "q", false, "Suppress progress output (for scripts and CI)")
}
