package release

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ViewCmd returns the release view command.
func ViewCmd() *cli.Command {
	return &cli.Command{
		Name:      "view",
		Aliases:   []string{"v"},
		Usage:     "View a release by its ID or tag",
		ArgsUsage: "<release-id-or-tag>",
		Flags: []cli.Flag{
			shared.RepoFlag,
		},
		Action: viewAction,
	}
}

func viewAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("release ID or tag is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	arg := cmd.Args().First()

	if id, perr := shared.ParseIndex(arg); perr == nil {
		r, gerr := forgejoSvc.GetRelease(cmdCtx.Owner, cmdCtx.Repo, id)
		if gerr != nil {
			outputSvc.PrintError(gerr)
			return cli.Exit("", 1)
		}
		return outputSvc.Print(r)
	}

	r, gerr := forgejoSvc.GetReleaseByTag(cmdCtx.Owner, cmdCtx.Repo, arg)
	if gerr != nil {
		outputSvc.PrintError(gerr)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(r)
}
