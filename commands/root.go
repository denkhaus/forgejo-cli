// Package commands contains the CLI commands for forgejo-cli.
package commands

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/denkhaus/forgejo-cli/commands/actions"
	"github.com/denkhaus/forgejo-cli/commands/admin"
	"github.com/denkhaus/forgejo-cli/commands/auth"
	"github.com/denkhaus/forgejo-cli/commands/block"
	"github.com/denkhaus/forgejo-cli/commands/branch"
	"github.com/denkhaus/forgejo-cli/commands/config"
	"github.com/denkhaus/forgejo-cli/commands/issue"
	"github.com/denkhaus/forgejo-cli/commands/milestone"
	"github.com/denkhaus/forgejo-cli/commands/org"
	"github.com/denkhaus/forgejo-cli/commands/pr"
	"github.com/denkhaus/forgejo-cli/commands/release"
	"github.com/denkhaus/forgejo-cli/commands/repo"
	"github.com/denkhaus/forgejo-cli/commands/user"
	"github.com/denkhaus/forgejo-cli/commands/wiki"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/hint"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/samber/do/v2"
	"github.com/urfave/cli/v3"
)

// version is set at build time via -ldflags. When unset (plain `go
// install <module>@<version>`), it falls back to the module version the
// toolchain embeds in the build info.
var version = "dev"

func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		if v, found := moduleVersionFrom(info); found {
			version = v
		}
	}
}

// moduleVersion reports the concrete module version embedded in the
// current binary's build info. Local source builds carry "(devel)" —
// reported as absent so they keep the "dev" default.
func moduleVersion() (string, bool) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "", false
	}
	return moduleVersionFrom(info)
}

// moduleVersionFrom extracts the concrete main-module version from a
// build info: present for `go install <module>@<version>` builds, absent
// for local source builds ("(devel)" or empty).
func moduleVersionFrom(info *debug.BuildInfo) (string, bool) {
	v := info.Main.Version
	if v == "" || v == "(devel)" {
		return "", false
	}
	return v, true
}

// Execute runs the CLI application.
func Execute() error {
	app := &cli.Command{
		Name:    constants.Forgejo,
		Usage:   "A smart CLI for Forgejo - token-efficient for LLM applications",
		Version: version,
		// Enable the built-in shell completion command (forgejo completion bash|zsh|fish|powershell).
		EnableShellCompletion: true,
		// Enable "did you mean?" suggestions for mistyped commands and flags.
		Suggest: true,
		// Append targeted "did you mean?" hints for mistyped flags on usage errors.
		OnUsageError: onUsageError,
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
			&cli.StringFlag{
				Name:    "config",
				Usage:   "Path to the config file (overrides the default; also $FORGEJO_CONFIG)",
				Sources: cli.EnvVars("FORGEJO_CONFIG"),
			},
		},
		Commands: []*cli.Command{
			auth.LoginCmd(),
			auth.LogoutCmd(),
			StatusCmd(),
			config.Command(),
			issue.Command(),
			pr.Command(),
			repo.Command(),
			milestone.Command(),
			release.Command(),
			org.Command(),
			wiki.Command(),
			user.Command(),
			block.Command(),
			admin.Command(),
			actions.Command(),
			branch.Command(),
			VersionCmd(),
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			// Initialize DI container.
			injector := di.GetOrCreateInjector(ctx)
			// --config / FORGEJO_CONFIG: register the config-file path override so
			// ConfigService loads (and login/logout writes) the requested file
			// instead of the global default (ADR 0008; no os.Getenv in config).
			if configPath := cmd.String("config"); configPath != "" {
				do.ProvideValue(injector, configPath)
			}
			return ctx, nil
		},
		After: func(_ context.Context, _ *cli.Command) error {
			// Cleanup is handled by the DI container
			return nil
		},
	}

	// Propagate the usage-error handler and suggestion engine across the whole
	// command tree (urfave/cli v3 does not inherit these from the root command).
	applyUsageHints(app)

	return app.Run(context.Background(), os.Args)
}

// applyUsageHints recursively enables the usage-error handler and the "did you
// mean?" suggestion engine on cmd and all of its subcommands.
func applyUsageHints(cmd *cli.Command) {
	cmd.Suggest = true
	cmd.OnUsageError = onUsageError
	for _, sub := range cmd.Commands {
		applyUsageHints(sub)
	}
}

// onUsageError replaces the default "Incorrect Usage" message with a concise
// message plus a "did you mean?" suggestion when a flag looks like a typo.
func onUsageError(_ context.Context, cmd *cli.Command, err error, _ bool) error {
	fmt.Fprintf(os.Stderr, "Incorrect Usage: %s\n", err.Error())

	if hint := flagSuggestion(err, cmd); hint != "" {
		fmt.Fprintf(os.Stderr, "Did you mean %q?\n", hint)
	}

	fmt.Fprintf(os.Stderr, "Run '%s --help' for usage.\n", strings.TrimSpace(cmd.FullName()))
	return cli.Exit("", 1)
}

// flagSuggestion extracts a mistyped flag from a "flag provided but not defined"
// error and returns the closest defined flag (e.g. "--repo"), or "".
func flagSuggestion(err error, cmd *cli.Command) string {
	if err == nil {
		return ""
	}
	const marker = "flag provided but not defined: "
	msg := err.Error()
	i := strings.Index(msg, marker)
	if i < 0 {
		return ""
	}
	rest := strings.TrimSpace(strings.TrimLeft(msg[i+len(marker):], "-"))
	if rest == "" {
		return ""
	}
	typed := strings.Fields(rest)[0]

	var defined []string
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			if n != "" {
				defined = append(defined, n)
				break
			}
		}
	}
	if s := shared.SuggestFlag(typed, defined); s != "" {
		return "--" + s
	}
	return ""
}
