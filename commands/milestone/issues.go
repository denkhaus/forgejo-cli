package milestone

import (
	"context"
	"fmt"
	"os"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// IssuesCmd returns the milestone issues command, which lists the issues
// belonging to a milestone.
func IssuesCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Issues,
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
	output.ApplyOutput(cmd, outputSvc)

	return performListMilestoneIssues(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), cmd.String("state"))
}

// performListMilestoneIssues lists issues in a milestone.
func performListMilestoneIssues(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, milestoneIDOrName, state string) error {
	// Resolve the milestone (id or name) to validate it and obtain its title
	// for filtering plus its progress counts.
	var milestone *models.Milestone
	var err error
	if id, perr := shared.ParseIndex(milestoneIDOrName); perr == nil {
		milestone, err = forgejoSvc.GetMilestone(owner, repo, id)
	} else {
		milestone, err = forgejoSvc.GetMilestoneByName(owner, repo, milestoneIDOrName)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	issues, err := forgejoSvc.ListIssues(owner, repo, forgejo_sdk.ListIssueOption{
		Milestones: []string{milestone.Title},
		State:      forgejo_sdk.StateType(state),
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
