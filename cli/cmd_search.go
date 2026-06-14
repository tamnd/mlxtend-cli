package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search mlxtend docs by title, category, or module",
		Long: `Search mlxtend docs whose title, category, or module contains <query>
(case-insensitive substring match).

Examples:
  mlx search classifier
  mlx search "feature selection"
  mlx search evaluate --output json
  mlx search pca --output url`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(0)
			q := args[0]
			a.progressf("searching for %q...", q)
			hits, err := a.client.Search(cmd.Context(), q, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(hits, len(hits))
		},
	}
}
