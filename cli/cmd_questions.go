package cli

import (
	"context"

	"github.com/spf13/cobra"
)

func (a *App) hotCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hot",
		Short: "Hot questions on Stack Overflow",
		RunE: func(cmd *cobra.Command, args []string) error {
			limit := a.effectiveLimit(25)
			a.progressf("fetching %d hot questions", limit)
			qs, err := a.client.Questions(context.Background(), "hot", limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(qs, len(qs))
		},
	}
}

func (a *App) bountiesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "bounties",
		Short: "Questions with active bounties",
		RunE: func(cmd *cobra.Command, args []string) error {
			limit := a.effectiveLimit(25)
			a.progressf("fetching %d featured (bounty) questions", limit)
			qs, err := a.client.FeaturedQuestions(context.Background(), limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(qs, len(qs))
		},
	}
}

func (a *App) unansweredCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unanswered",
		Short: "Questions without an accepted answer",
		RunE: func(cmd *cobra.Command, args []string) error {
			limit := a.effectiveLimit(25)
			a.progressf("fetching %d unanswered questions", limit)
			qs, err := a.client.UnansweredQuestions(context.Background(), limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(qs, len(qs))
		},
	}
}

func (a *App) newestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "newest",
		Short: "Newest questions on Stack Overflow",
		RunE: func(cmd *cobra.Command, args []string) error {
			limit := a.effectiveLimit(25)
			a.progressf("fetching %d newest questions", limit)
			qs, err := a.client.Questions(context.Background(), "creation", limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(qs, len(qs))
		},
	}
}
