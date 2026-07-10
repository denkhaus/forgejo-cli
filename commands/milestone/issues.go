package milestone

import (
	"context"
	"fmt"
	"os"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// IssuesCmd returns the milestone issues command, which lists the issues
// belonging to a milestone.
func IssuesCmd() *cli.Command {
	return &cli.Command{
		Name:      "issues",
		Usage:     "List issues in a milestone",
		ArgsUsage: "<milestone-id-or-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.ColorFlag,
			&cli.StringFlag{
				Name:  "state",
				Usage: "Filter by state (open, closed, all)",
				Value: "all",
			},
		},
		Action: issuesAction,
	}
}

func issuesAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("milestone id or name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	applyOutput(cmd, outputSvc)

	// Resolve the milestone (id or name) to validate it and obtain its title
	// for filtering plus its progress counts.
	arg := cmd.Args().First()
	var milestone *models.Milestone
	if id, perr := shared.ParseIndex(arg); perr == nil {
		milestone, err = forgejoSvc.GetMilestone(cmdCtx.Owner, cmdCtx.Repo, id)
	} else {
		milestone, err = forgejoSvc.GetMilestoneByName(cmdCtx.Owner, cmdCtx.Repo, arg)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	issues, err := forgejoSvc.ListIssues(cmdCtx.Owner, cmdCtx.Repo, forgejo_sdk.ListIssueOption{
		Milestones: []string{milestone.Title},
		State:      forgejo_sdk.StateType(cmd.String("state")),
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Progress summary on stderr keeps the issues list on stdout pipeable.
	fmt.Fprintf(os.Stderr, "Milestone %q: %d open, %d closed\n",
		milestone.Title, milestone.OpenIssues, milestone.ClosedIssues)

	return outputSvc.PrintIssues(issues)
}
