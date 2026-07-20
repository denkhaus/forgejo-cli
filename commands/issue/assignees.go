package issue

import (
	"context"
	"slices"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// AssigneesCmd returns the issue assignees command.
func AssigneesCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Assignees,
		Aliases:   []string{"assignee"},
		Usage:     "Set or modify an issue's assignees",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "set", Usage: "Replace assignees (comma-separated usernames)"},
			&cli.StringFlag{Name: "add", Usage: "Add assignees (comma-separated usernames)"},
			&cli.StringFlag{Name: "remove", Usage: "Remove assignees (comma-separated usernames)"},
		},
		// The "list" subcommand lists assignable users; when the first
		// argument is not a subcommand (e.g. an issue number) the Action
		// above handles set/add/remove as before.
		Commands: []*cli.Command{
			AssigneesListCmd(),
		},
		Action: assigneesAction,
	}
}

func assigneesAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	set := cmd.String("set")
	add := cmd.String("add")
	remove := cmd.String("remove")

	return doSetAssignees(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, set, add, remove)
}

// doSetAssignees sets, adds, or removes assignees from an issue.
func doSetAssignees(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, set, add, remove string) error {
	var next []string
	if set != "" {
		next = shared.ParseIDList(set)
	} else {
		issue, gerr := forgejoSvc.GetIssue(owner, repo, index)
		if gerr != nil {
			outputSvc.PrintError(gerr)
			return gerr
		}
		for _, a := range issue.Assignees {
			next = append(next, a.UserName)
		}
		for _, a := range shared.ParseIDList(add) {
			if !slices.Contains(next, a) {
				next = append(next, a)
			}
		}
		for _, a := range shared.ParseIDList(remove) {
			next = slices.DeleteFunc(next, func(s string) bool { return s == a })
		}
	}

	issue, err := forgejoSvc.UpdateIssue(owner, repo, index, forgejo_sdk.EditIssueOption{
		Assignees: next,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return err
	}

	return outputSvc.Print(issue)
}
