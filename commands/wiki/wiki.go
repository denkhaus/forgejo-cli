// Package wiki provides wiki-related CLI commands for forgejo-cli.
package wiki

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the wiki command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "wiki",
		Usage: "Manage repository wiki pages",
		Commands: []*cli.Command{
			ListCmd(),
			GetCmd(),
			CreateCmd(),
			UpdateCmd(),
			DeleteCmd(),
		},
	}
}

// GetCmd returns the wiki get command.
func GetCmd() *cli.Command {
	return &cli.Command{
		Name:      "get",
		Usage:     "Get a wiki page",
		ArgsUsage: "<page-name>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    getAction,
	}
}

// DeleteCmd returns the wiki delete command.
func DeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Aliases:   []string{"rm"},
		Usage:     "Delete a wiki page",
		ArgsUsage: "<page-name>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    deleteAction,
	}
}

func getAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("page name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	page, err := forgejoSvc.GetWikiPage(cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First())
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(page)
}

func deleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("page name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	name := cmd.Args().First()

	if err := forgejoSvc.DeleteWikiPage(cmdCtx.Owner, cmdCtx.Repo, name); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted wiki page %s", name))
}
