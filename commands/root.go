// Package commands contains the CLI commands for forgejo-cli.
package commands

import (
	"context"
	"os"

	"github.com/denkhaus/forgejo-cli/commands/auth"
	"github.com/denkhaus/forgejo-cli/commands/branch"
	"github.com/denkhaus/forgejo-cli/commands/issue"
	"github.com/denkhaus/forgejo-cli/commands/pr"
	"github.com/denkhaus/forgejo-cli/commands/repo"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/hint"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// version is set at build time via -ldflags
var version = "dev"

// Execute runs the CLI application.
func Execute() error {
	app := &cli.Command{
		Name:    "forgejo",
		Usage:   "A smart CLI for Forgejo - token-efficient for LLM applications",
		Version: version,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  shared.NoHintsFlag.Name,
				Usage: shared.NoHintsFlag.Usage,
				Action: func(ctx context.Context, _ *cli.Command, val bool) error {
					if val {
						hintSvc := di.MustInvoke[hint.HintService](ctx)
						hintSvc.SetEnabled(false)
					}
					return nil
				},
			},
		},
		Commands: []*cli.Command{
			auth.LoginCmd(),
			auth.LogoutCmd(),
			issue.Command(),
			pr.Command(),
			repo.Command(),
			branch.Command(),
			VersionCmd(),
		},
		Before: func(ctx context.Context, _ *cli.Command) (context.Context, error) {
			// Initialize DI container
			_ = di.GetOrCreateInjector(ctx)
			return ctx, nil
		},
		After: func(_ context.Context, _ *cli.Command) error {
			// Cleanup is handled by the DI container
			return nil
		},
	}

	return app.Run(context.Background(), os.Args)
}
