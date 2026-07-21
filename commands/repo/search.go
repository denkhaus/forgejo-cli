package repo

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// SearchCmd returns the repo search command.
func SearchCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.Search,
		Aliases: []string{"find"},
		Usage:   "Search repositories",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "query",
				Aliases: []string{"q"},
				Usage:   "Keyword to search for",
			},
			&cli.StringFlag{
				Name:  "topic",
				Usage: "Search repositories with this topic",
			},
			&cli.BoolFlag{
				Name:  "private",
				Usage: "Limit to private repositories",
			},
			shared.AllFlag,
			shared.OutputFlag,
			shared.ColorFlag,
			shared.FieldsFlag,
			shared.LimitFlag(5),
			shared.PageFlag(),
		},
		Action: searchAction,
	}
}

func searchAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	keyword := cmd.String("query")
	topic := cmd.String("topic")
	private := cmd.Bool("private")
	page := cmd.Int("page")
	limit := cmd.Int("limit")

	return performSearchRepos(outputSvc, forgejoSvc, keyword, topic, private, page, limit)
}

// performSearchRepos searches for repositories matching the given criteria.
func performSearchRepos(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, keyword, topic string, private bool, page, limit int) error {
	opts := forgejo_sdk.SearchRepoOptions{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     page,
			PageSize: limit,
		},
	}

	if topic != "" {
		opts.Keyword = topic
		opts.KeywordIsTopic = true
	} else if keyword != "" {
		opts.Keyword = keyword
	}

	if private {
		privateVal := true
		opts.IsPrivate = &privateVal
	}

	repos, err := forgejoSvc.SearchRepos(opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintRepos(repos)
}
