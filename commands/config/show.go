package config

import (
	"context"

	configsvc "github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// showCmd returns the config show command.
func showCmd() *cli.Command {
	return &cli.Command{
		Name:   constants.Show,
		Usage:  "Show effective configuration",
		Action: showAction,
	}
}

func showAction(ctx context.Context, _ *cli.Command) error {
	cfg := di.MustInvoke[configsvc.ConfigService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performShow(cfg, outputSvc)
}

// performShow displays the effective configuration using the provided services.
func performShow(cfg configsvc.ConfigService, outputSvc output.OutputService) error {
	return outputSvc.Print(map[string]any{
		"url":           cfg.GetForgejoURL(),
		"token_present": cfg.GetForgejoToken() != "",
		"output_format": cfg.GetOutputFormat(),
		"hints_enabled": cfg.IsHintsEnabled(),
	})
}
