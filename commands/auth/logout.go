// Package auth provides authentication commands for the forgejo-cli application.
package auth

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/auth"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// LogoutCmd returns the logout command.
func LogoutCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Logout,
		Usage: "Remove stored authentication credentials",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "purge",
				Aliases: []string{"p"},
				Usage:   "Also remove the entire config directory",
				Value:   false,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			purge := cmd.Bool("purge")

			_ = di.GetOrCreateInjector(ctx)
			authSvc := di.MustInvoke[auth.AuthService](ctx)
			outSvc := di.MustInvoke[output.OutputService](ctx)

			return performLogout(authSvc, outSvc, purge)
		},
	}
}

// performLogout executes the logout operation using the provided services.
func performLogout(authSvc auth.AuthService, outSvc output.OutputService, purge bool) error {
	if err := authSvc.Logout(purge); err != nil {
		return err
	}

	if purge {
		return outSvc.PrintSuccess("Logged out and removed config directory")
	}
	return outSvc.PrintSuccess("Logged out")
}
