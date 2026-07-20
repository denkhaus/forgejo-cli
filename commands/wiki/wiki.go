// Package wiki provides wiki-related CLI commands for forgejo-cli.
package wiki

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the wiki command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  constants.Wiki,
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
		Name:      constants.Get,
		Usage:     "Get a wiki page",
		ArgsUsage: "<page-name>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    getAction,
	}
}

// DeleteCmd returns the wiki delete command.
func DeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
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

	if err := doGetWikiPage(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doGetWikiPage retrieves a wiki page. Extracted for testing.
func doGetWikiPage(out output.OutputService, svc shared.ForgejoService, owner, repo, name string) error {
	page, err := svc.GetWikiPage(owner, repo, name)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(page)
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

	if err := doDeleteWikiPage(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDeleteWikiPage deletes a wiki page. Extracted for testing.
func doDeleteWikiPage(out output.OutputService, svc shared.ForgejoService, owner, repo, name string) error {
	if err := svc.DeleteWikiPage(owner, repo, name); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted wiki page %s", name))
}
