package branch

import (
	"context"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ProtectCmd returns the branch protect command.
func ProtectCmd() *cli.Command {
	return &cli.Command{
		Name:      "protect",
		Usage:     "Add branch protection rules",
		ArgsUsage: "<branch-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.IntFlag{
				Name:  "required-approvals",
				Usage: "Number of approvals required before merge (default 0)",
				Value: 0,
			},
			&cli.BoolFlag{
				Name:  "enable-push",
				Usage: "Allow pushes (otherwise pushing is restricted to admins only)",
			},
		},
		Action: protectAction,
	}
}

func protectAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("branch name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opt := models.CreateBranchProtectionOption{
		BranchName:        cmd.Args().First(),
		EnablePush:        cmd.Bool("enable-push"),
		RequiredApprovals: int64(cmd.Int("required-approvals")),
	}

	bp, err := forgejoSvc.CreateBranchProtection(cmdCtx.Owner, cmdCtx.Repo, opt)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(bp)
}
