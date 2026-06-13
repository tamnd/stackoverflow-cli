package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (a *App) userCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "user <user-id>",
		Short: "Stack Overflow user profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return codeError(exitUsage, fmt.Errorf("user-id must be a number: %v", err))
			}
			a.progressf("fetching user %d", id)
			u, err := a.client.User(context.Background(), id)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render(u)
		},
	}
}
