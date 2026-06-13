package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	var tagged string
	var sort string

	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search Stack Overflow questions",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := args[0]
			if sort != "" {
				switch sort {
				case "relevance", "votes", "creation", "activity":
				default:
					return codeError(exitUsage, fmt.Errorf("unknown sort %q; use relevance, votes, creation, or activity", sort))
				}
			}
			limit := a.effectiveLimit(25)
			a.progressf("searching for %q (sort=%s, tagged=%s, limit=%d)", q, sort, tagged, limit)
			qs, err := a.client.Search(context.Background(), q, tagged, sort, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(qs, len(qs))
		},
	}

	cmd.Flags().StringVar(&tagged, "tagged", "", "restrict results to questions with this tag")
	cmd.Flags().StringVar(&sort, "sort", "relevance", "sort order: relevance|votes|creation|activity")
	return cmd
}
