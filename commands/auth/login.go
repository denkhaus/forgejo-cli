// Package auth provides authentication commands for the forgejo-cli application.
package auth

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/auth"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// LoginCmd returns the login command.
func LoginCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Login,
		Usage: "Authenticate with a Forgejo server",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "url",
				Aliases:  []string{"u"},
				Usage:    "Forgejo server URL",
				Required: true,
			},
			&cli.StringFlag{
				Name:     "token",
				Aliases:  []string{"t"},
				Usage:    "API token for authentication",
				Required: true,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			forgejoURL := cmd.String("url")
			token := cmd.String("token")

			authSvc := di.MustInvoke[auth.AuthService](ctx)
			outSvc := di.MustInvoke[output.OutputService](ctx)

			return performLogin(authSvc, outSvc, forgejoURL, token)
		},
	}
}

// performLogin executes the login operation using the provided services.
func performLogin(authSvc auth.AuthService, outSvc output.OutputService, forgejoURL, token string) error {
	username, err := authSvc.Login(forgejoURL, token)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	return outSvc.PrintSuccess(fmt.Sprintf("Logged in as @%s to %s", username, forgejoURL))
}
