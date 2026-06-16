package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) listCmd() *cobra.Command {
	var vol int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List VLDB papers for a volume",
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit := a.effectiveLimit(0)
			a.progressf("fetching vol %d …", vol)
			papers, err := a.client.List(cmd.Context(), vol, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(papers, len(papers))
		},
	}
	cmd.Flags().IntVar(&vol, "vol", 20, "VLDB volume number (vol 1 = 2007)")
	return cmd
}
