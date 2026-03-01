package commands

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/auth"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/urfave/cli/v3"
)

// LoginCmd returns the login command.
func LoginCmd() *cli.Command {
	return &cli.Command{
		Name:  "login",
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

			injector := di.GetOrCreateInjector(ctx)
			authSvc := di.MustInvoke[auth.AuthService](injector)

			username, err := authSvc.Login(forgejoURL, token)
			if err != nil {
				return fmt.Errorf("login failed: %w", err)
			}

			fmt.Printf("Logged in as @%s to %s\n", username, forgejoURL)
			return nil
		},
	}
}
