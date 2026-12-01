package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	var vol int
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search VLDB papers by title or authors",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			if query == "" {
				return codeError(exitUsage, fmt.Errorf("query cannot be empty"))
			}
			limit := a.effectiveLimit(0)
			a.progressf("searching vol %d for %q …", vol, query)
			papers, err := a.client.Search(cmd.Context(), query, vol, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(papers, len(papers))
		},
	}
	cmd.Flags().IntVar(&vol, "vol", 20, "VLDB volume number to search (vol 1 = 2007)")
	return cmd
}
