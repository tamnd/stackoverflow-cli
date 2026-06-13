package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (a *App) answersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "answers <question-id>",
		Short: "Answers for a Stack Overflow question",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return codeError(exitUsage, fmt.Errorf("question-id must be a number: %v", err))
			}
			limit := a.effectiveLimit(30)
			a.progressf("fetching answers for question %d", id)
			answers, err := a.client.Answers(context.Background(), id, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(answers, len(answers))
		},
	}
}
