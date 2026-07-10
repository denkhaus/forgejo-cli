package config

import (
	"context"

	configsvc "github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// testCmd returns the config test command.
func testCmd() *cli.Command {
	return &cli.Command{
		Name:   "test",
		Usage:  "Test the connection to the Forgejo server",
		Action: testAction,
	}
}

func testAction(ctx context.Context, _ *cli.Command) error {
	cfg := di.MustInvoke[configsvc.ConfigService](ctx)
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	user, err := forgejoSvc.GetMyUserInfo()

	result := map[string]any{
		"url": cfg.GetForgejoURL(),
		"ok":  err == nil,
	}
	if err != nil {
		result["error"] = err.Error()
	} else if user != nil {
		result["user"] = user.UserName
	}

	return outputSvc.Print(result)
}
