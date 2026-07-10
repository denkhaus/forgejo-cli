package issue

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// MilestoneCmd returns the issue milestone command group.
func MilestoneCmd() *cli.Command {
	return &cli.Command{
		Name:    "milestone",
		Aliases: []string{"ms"},
		Usage:   "Set or clear an issue's milestone",
		Commands: []*cli.Command{
			milestoneSetCmd(),
			milestoneClearCmd(),
		},
	}
}

func milestoneSetCmd() *cli.Command {
	return &cli.Command{
		Name:      "set",
		Usage:     "Set an issue's milestone",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "milestone", Aliases: []string{"m"}, Usage: "Milestone id or name", Required: true},
		},
		Action: milestoneSetAction,
	}
}

func milestoneClearCmd() *cli.Command {
	return &cli.Command{
		Name:      "clear",
		Usage:     "Clear an issue's milestone",
		ArgsUsage: "<issue-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    milestoneClearAction,
	}
}

func milestoneSetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	id, err := resolveMilestoneNameToID(forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.String("milestone"))
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	issue, err := forgejoSvc.UpdateIssue(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.EditIssueOption{
		Milestone: &id,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(issue)
}

func milestoneClearAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	zero := int64(0)
	issue, err := forgejoSvc.UpdateIssue(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.EditIssueOption{
		Milestone: &zero,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Cleared milestone for issue #%d", issue.Index))
}

// resolveMilestoneNameToID resolves a milestone id-or-name to a numeric ID.
func resolveMilestoneNameToID(svc shared.ForgejoService, owner, repo, idOrName string) (int64, error) {
	if id, err := shared.ParseIndex(idOrName); err == nil {
		return id, nil
	}
	m, err := svc.GetMilestoneByName(owner, repo, idOrName)
	if err != nil {
		return 0, err
	}
	return m.ID, nil
}
