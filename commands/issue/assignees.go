package issue

import (
	"context"
	"slices"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// AssigneesCmd returns the issue assignees command.
func AssigneesCmd() *cli.Command {
	return &cli.Command{
		Name:      "assignees",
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

	var next []string
	if set := cmd.String("set"); set != "" {
		next = shared.ParseIDList(set)
	} else {
		issue, gerr := forgejoSvc.GetIssue(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
		if gerr != nil {
			outputSvc.PrintError(gerr)
			return cli.Exit("", 1)
		}
		for _, a := range issue.Assignees {
			next = append(next, a.UserName)
		}
		for _, a := range shared.ParseIDList(cmd.String("add")) {
			if !slices.Contains(next, a) {
				next = append(next, a)
			}
		}
		for _, a := range shared.ParseIDList(cmd.String("remove")) {
			next = slices.DeleteFunc(next, func(s string) bool { return s == a })
		}
	}

	issue, err := forgejoSvc.UpdateIssue(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.EditIssueOption{
		Assignees: next,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(issue)
}
