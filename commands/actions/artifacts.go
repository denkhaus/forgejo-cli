package actions

import (
	"context"
	"fmt"
	"io"
	"os"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// artifactsCmd returns the `actions artifacts` subgroup (plan 0001 W4).
func artifactsCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Artifacts,
		Usage: "Manage workflow-run artifacts",
		Commands: []*cli.Command{
			artifactListCmd(),
			artifactViewCmd(),
			artifactDownloadCmd(),
			artifactDeleteCmd(),
		},
	}
}

// --- repo-scoped: actions artifacts list ---

func artifactListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List repository action artifacts",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.ColorFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			shared.ArtifactNameFlag,
			shared.LimitFlag(10),
			shared.PageFlag(),
		},
		Action: artifactListAction,
	}
}

func artifactListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))

	if err := doListActionArtifacts(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Int("page"), cmd.Int("limit"), cmd.Bool("all"), cmd.String("name")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListActionArtifacts lists repo-scoped artifacts. Extracted for testing.
func doListActionArtifacts(out output.OutputService, svc shared.ForgejoService, owner, repo string, page, limit int, fetchAll bool, name string) error {
	opts := forgejo_sdk.ListActionArtifactsOption{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}
	if name != "" {
		opts.Name = name
	}
	var artifacts []*models.ActionArtifact
	var err error
	if fetchAll {
		artifacts, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionArtifact, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return svc.ListActionArtifacts(owner, repo, opts)
		}, shared.DefaultPaginationSize)
	} else {
		artifacts, err = svc.ListActionArtifacts(owner, repo, opts)
	}
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionArtifacts(artifacts)
}

// --- run-scoped: actions runs artifacts <run-number> ---

func runArtifactsCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Artifacts,
		Usage:     "List the artifacts of a workflow run (by run-number, the # from `runs list`)",
		ArgsUsage: "<run-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.ColorFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			shared.ArtifactNameFlag,
			shared.LimitFlag(10),
			shared.PageFlag(),
		},
		Action: runArtifactsAction,
	}
}

func runArtifactsAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))

	if err := doListActionRunArtifacts(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, cmd.Int("page"), cmd.Int("limit"), cmd.Bool("all"), cmd.String("name")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListActionRunArtifacts lists a run's artifacts by run-number. Extracted for testing.
func doListActionRunArtifacts(out output.OutputService, svc shared.ForgejoService, owner, repo string, runNumber int64, page, limit int, fetchAll bool, name string) error {
	runID, err := shared.ResolveRunID(svc, owner, repo, runNumber)
	if err != nil {
		out.PrintError(err)
		return err
	}
	opts := forgejo_sdk.ListActionArtifactsOption{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}
	if name != "" {
		opts.Name = name
	}
	var artifacts []*models.ActionArtifact
	if fetchAll {
		artifacts, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionArtifact, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return svc.ListActionRunArtifacts(owner, repo, runID, opts)
		}, shared.DefaultPaginationSize)
	} else {
		artifacts, err = svc.ListActionRunArtifacts(owner, repo, runID, opts)
	}
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionArtifacts(artifacts)
}

// --- actions artifacts view <id> ---

func artifactViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
		Usage:     "Show details of an action artifact (by id, the # from `artifacts list`)",
		ArgsUsage: "<artifact-id>",
		Flags:     []cli.Flag{shared.RepoFlag, shared.OutputFlag},
		Action:    artifactViewAction,
	}
}

func artifactViewAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	if err := doViewActionArtifact(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doViewActionArtifact views a single artifact by id. Extracted for testing.
func doViewActionArtifact(out output.OutputService, svc shared.ForgejoService, owner, repo string, artifactID int64) error {
	artifact, err := svc.GetActionArtifact(owner, repo, artifactID)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionArtifacts([]*models.ActionArtifact{artifact})
}

// --- actions artifacts download <id> ---

func artifactDownloadCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Download,
		Aliases:   []string{"dl"},
		Usage:     "Download an action artifact's ZIP archive (by id, the # from `artifacts list`)",
		ArgsUsage: "<artifact-id>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "out", Aliases: []string{"o"}, Usage: "Write the artifact ZIP to <path> instead of stdout"},
		},
		Action: artifactDownloadAction,
	}
}

func artifactDownloadAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doDownloadActionArtifact(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, cmd.String("out")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDownloadActionArtifact streams an artifact's ZIP to stdout, or to outPath
// when set. The SDK follows the storage 302 internally.
func doDownloadActionArtifact(out output.OutputService, svc shared.ForgejoService, owner, repo string, artifactID int64, outPath string) error {
	r, err := svc.DownloadActionArtifact(owner, repo, artifactID)
	if err != nil {
		out.PrintError(err)
		return err
	}
	defer r.Close() //nolint:errcheck // consumed stream; close error not actionable

	if outPath == "" {
		if _, err := io.Copy(os.Stdout, r); err != nil {
			out.PrintError(err)
			return err
		}
		return nil
	}

	// File mode: close explicitly so a delayed flush failure surfaces (disk full,
	// NFS), and remove the file on any write/close error so a partial ZIP never
	// looks complete to the caller.
	f, ferr := os.Create(outPath)
	if ferr != nil {
		out.PrintError(ferr)
		return ferr
	}
	_, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(outPath) //nolint:errcheck // best-effort cleanup of a partial file
		out.PrintError(copyErr)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(outPath) //nolint:errcheck // best-effort cleanup
		out.PrintError(closeErr)
		return closeErr
	}
	return nil
}

// --- actions artifacts delete <id> ---

func artifactDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete an action artifact by id (the # from `artifacts list`)",
		ArgsUsage: "<artifact-id>",
		Flags:     []cli.Flag{shared.RepoFlag, shared.YesFlag},
		Action:    artifactDeleteAction,
	}
}

func artifactDeleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// Deleting an artifact is irreversible — confirm unless --yes.
	if !cmd.Bool("yes") {
		if err := shared.ConfirmDestructive(fmt.Sprintf("delete artifact %d", cmdCtx.Index)); err != nil {
			return cli.Exit(err.Error(), 1)
		}
	}

	if err := doDeleteActionArtifact(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDeleteActionArtifact deletes an artifact by id. Extracted for testing.
func doDeleteActionArtifact(out output.OutputService, svc shared.ForgejoService, owner, repo string, artifactID int64) error {
	if err := svc.DeleteActionArtifact(owner, repo, artifactID); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted artifact %d", artifactID))
}
