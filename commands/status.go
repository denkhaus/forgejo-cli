package commands

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// StatusCmd returns the status command.
func StatusCmd() *cli.Command {
	return &cli.Command{
		Name:   constants.Status,
		Usage:  "Show authentication and connection status",
		Action: statusAction,
	}
}

func statusAction(ctx context.Context, _ *cli.Command) error {
	cfg := di.MustInvoke[config.ConfigService](ctx)
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performStatus(cfg, forgejoSvc, outputSvc)
}

// performStatus displays the authentication and connection status using the provided services.
func performStatus(cfg config.ConfigService, forgejoSvc shared.ForgejoService, outputSvc output.OutputService) error {
	result := map[string]any{
		"url":           cfg.GetForgejoURL(),
		"token_present": cfg.GetForgejoToken() != "",
		"authenticated": false,
	}

	if user, err := forgejoSvc.GetMyUserInfo(); err == nil && user != nil {
		result["authenticated"] = true
		result["user"] = user.UserName
	}

	return outputSvc.Print(result)
}
