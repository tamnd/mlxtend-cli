package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) docsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "docs",
		Short: "List all mlxtend user guide docs",
		Long: `List every user guide page from the mlxtend documentation site.

Each record includes the doc's rank, title, category, module, and full URL.
Use --output to change the format.

Examples:
  mlx docs
  mlx docs --limit 20
  mlx docs --output json
  mlx docs --output url`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(0)
			a.progressf("fetching mlxtend docs...")
			docs, err := a.client.Docs(cmd.Context(), n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(docs, len(docs))
		},
	}
}
