package testutil

import (
	"context"

	"github.com/urfave/cli/v3"
)

// RunAsSubcommand runs cmd under a throwaway root command, the way the real
// CLI tree does, and returns whatever the action returns. The root's
// ExitErrHandler swallows the exit: urfave/cli otherwise prints an ExitCoder's
// message and calls OsExiter at the root, which would end the test binary
// instead of handing the error to the test.
func RunAsSubcommand(ctx context.Context, cmd *cli.Command, args ...string) error {
	root := &cli.Command{
		Name:           "forgejo",
		Commands:       []*cli.Command{cmd},
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
	}
	return root.Run(ctx, append([]string{"forgejo", cmd.Name}, args...))
}
