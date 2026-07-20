package issue

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// MilestoneCmd returns the issue milestone command group.
func MilestoneCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.Milestone,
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
		Name:      constants.Set,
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
		Name:      constants.Clear,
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

	milestone := cmd.String("milestone")
	return doSetMilestone(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, milestone)
}

// doSetMilestone sets a milestone on an issue by ID or name.
func doSetMilestone(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, milestone string) error {
	id, err := resolveMilestoneNameToID(forgejoSvc, owner, repo, milestone)
	if err != nil {
		outputSvc.PrintError(err)
		return err
	}

	issue, err := forgejoSvc.UpdateIssue(owner, repo, index, forgejo_sdk.EditIssueOption{
		Milestone: &id,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return err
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

	return doClearMilestone(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
}

// doClearMilestone removes the milestone from an issue.
func doClearMilestone(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64) error {
	zero := int64(0)
	issue, err := forgejoSvc.UpdateIssue(owner, repo, index, forgejo_sdk.EditIssueOption{
		Milestone: &zero,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return err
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
