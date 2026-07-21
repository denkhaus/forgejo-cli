package actions

import (
	"context"
	"fmt"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// dispatchCmd returns the `actions dispatch` command.
func dispatchCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Dispatch,
		Usage:     "Trigger a workflow run via workflow_dispatch",
		ArgsUsage: "<workflow-filename>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			&cli.StringFlag{Name: "ref", Usage: "Branch or tag to run the workflow on (default: default branch)"},
			&cli.StringSliceFlag{Name: "input", Usage: "Workflow input as key=value (repeatable)"},
		},
		Action: dispatchAction,
	}
}

func dispatchAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("workflow filename is required", 1)
	}

	inputs, err := parseInputs(cmd.StringSlice("input"))
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if err := doDispatchWorkflow(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), cmd.String("ref"), inputs); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// parseInputs parses repeatable --input key=value flags into a workflow inputs
// map. An entry must contain "=" and a non-empty key; the value may be empty and
// may itself contain "=". A nil/empty slice yields nil (no inputs).
func parseInputs(raw []string) (map[string]any, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	inputs := make(map[string]any, len(raw))
	for _, kv := range raw {
		key, value, found := strings.Cut(kv, "=")
		if !found || key == "" {
			return nil, fmt.Errorf("invalid --input %q: expected key=value", kv)
		}
		inputs[key] = value
	}
	return inputs, nil
}

// doDispatchWorkflow triggers a workflow dispatch run. Extracted for testing.
//
// Forgejo responds with 204 No Content (no created-run body), so there is
// nothing to render here — confirm the dispatch and point the user at
// `actions runs list` to see the triggered run.
func doDispatchWorkflow(out output.OutputService, svc shared.ForgejoService, owner, repo, workflowFilename, ref string, inputs map[string]any) error {
	if _, err := svc.DispatchWorkflow(owner, repo, workflowFilename, forgejo_sdk.WorkflowDispatchOption{
		Ref:    ref,
		Inputs: inputs,
	}); err != nil {
		out.PrintError(err)
		return err
	}
	msg := fmt.Sprintf("Dispatched %s; see `actions runs list`", workflowFilename)
	if ref != "" {
		msg = fmt.Sprintf("Dispatched %s on %s; see `actions runs list`", workflowFilename, ref)
	}
	return out.PrintSuccess(msg)
}
