package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/vldb-cli/vldb"
)

func (a *App) volumesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "volumes",
		Short: "List available VLDB volumes",
		RunE: func(cmd *cobra.Command, _ []string) error {
			vols := vldb.Volumes()
			return a.render(vols)
		},
	}
}
