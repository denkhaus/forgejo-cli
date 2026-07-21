package release

import (
	"context"
	"fmt"
	"os"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// AssetsCmd returns the release assets command group.
func AssetsCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Assets,
		Usage: "Manage release assets",
		Commands: []*cli.Command{
			assetsListCmd(),
			assetsUploadCmd(),
			assetsDeleteCmd(),
		},
	}
}

func assetsListCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.List,
		Aliases:   []string{"ls"},
		Usage:     "List assets attached to a release",
		ArgsUsage: "<release-id>",
		Flags:     []cli.Flag{shared.RepoFlag, shared.OutputFlag, shared.FieldsFlag, shared.ColorFlag},
		Action:    assetsListAction,
	}
}

func assetsUploadCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Upload,
		Usage:     "Upload an asset to a release",
		ArgsUsage: "<release-id> <file>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    assetsUploadAction,
	}
}

func assetsDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete an asset from a release",
		ArgsUsage: "<release-id> <asset-id>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    assetsDeleteAction,
	}
}

func assetsListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, releaseID, err := parseReleaseArg(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	return performListAssets(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, releaseID)
}

// performListAssets lists assets for a release.
func performListAssets(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, releaseID int64) error {
	assets, err := forgejoSvc.ListReleaseAttachments(owner, repo, releaseID, forgejo_sdk.ListReleaseAttachmentsOptions{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(assets)
}

func assetsUploadAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, releaseID, err := parseReleaseArg(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() < 2 {
		return cli.Exit("file path is required", 1)
	}

	filePath := cmd.Args().Get(1)
	f, oerr := os.Open(filePath)
	if oerr != nil {
		return cli.Exit(fmt.Sprintf("opening file: %v", oerr), 1)
	}
	defer shared.SafeClose(f)

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performUploadAsset(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, releaseID, f, filePath)
}

// performUploadAsset uploads a file as a release asset.
func performUploadAsset(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, releaseID int64, file *os.File, filePath string) error {
	asset, err := forgejoSvc.CreateReleaseAttachment(owner, repo, releaseID, file, filePath)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(asset)
}

func assetsDeleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, releaseID, err := parseReleaseArg(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() < 2 {
		return cli.Exit("asset ID is required", 1)
	}

	assetID, perr := shared.ParseIndex(cmd.Args().Get(1))
	if perr != nil {
		return cli.Exit("invalid asset ID: "+perr.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performDeleteAsset(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, releaseID, assetID)
}

// performDeleteAsset deletes an asset from a release.
func performDeleteAsset(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, releaseID, assetID int64) error {
	if err := forgejoSvc.DeleteReleaseAttachment(owner, repo, releaseID, assetID); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted asset %d from release %d", assetID, releaseID))
}

// performDeleteAssetByName is a helper for testing with string asset IDs.
func performDeleteAssetByName(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, releaseID int64, assetIDStr string) error {
	assetID, err := shared.ParseIndex(assetIDStr)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return performDeleteAsset(outputSvc, forgejoSvc, owner, repo, releaseID, assetID)
}

// parseReleaseArg parses the repo context and the first positional arg as a release ID.
func parseReleaseArg(cmd *cli.Command) (*shared.CommandContext, int64, error) {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return nil, 0, err
	}
	if cmd.NArg() == 0 {
		return nil, 0, fmt.Errorf("release ID is required")
	}
	releaseID, perr := shared.ParseIndex(cmd.Args().First())
	if perr != nil {
		return nil, 0, fmt.Errorf("invalid release ID: %w", perr)
	}
	return cmdCtx, releaseID, nil
}
