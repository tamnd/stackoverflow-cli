package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) tagsCmd() *cobra.Command {
	var sort string

	cmd := &cobra.Command{
		Use:   "tags",
		Short: "Popular tags on Stack Overflow",
		RunE: func(cmd *cobra.Command, args []string) error {
			if sort != "" {
				switch sort {
				case "popular", "name", "activity":
				default:
					return codeError(exitUsage, fmt.Errorf("unknown sort %q; use popular, name, or activity", sort))
				}
			}
			limit := a.effectiveLimit(30)
			a.progressf("fetching %d tags (sort=%s)", limit, sort)
			tags, err := a.client.Tags(context.Background(), sort, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(tags, len(tags))
		},
	}

	cmd.Flags().StringVar(&sort, "sort", "popular", "sort order: popular|name|activity")
	return cmd
}
