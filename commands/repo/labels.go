package repo

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// LabelsCmd returns the repo labels command group.
func LabelsCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Labels,
		Usage: "Manage repository labels",
		Commands: []*cli.Command{
			labelsListCmd(),
			labelsCreateCmd(),
			labelsUpdateCmd(),
			labelsDeleteCmd(),
		},
	}
}

func labelsListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List repository labels",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.AllFlag,
		},
		Action: labelsListAction,
	}
}

func labelsCreateCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Create,
		Usage: "Create a repository label",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "name", Usage: "Label name", Required: true},
			&cli.StringFlag{Name: "color", Usage: "Hex color, e.g. #00aabb or 00aabb"},
			&cli.StringFlag{Name: "description", Usage: "Label description"},
		},
		Action: labelsCreateAction,
	}
}

func labelsUpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Update,
		Aliases:   []string{"edit"},
		Usage:     "Update a repository label",
		ArgsUsage: "<label-id-or-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "name", Usage: "New label name"},
			&cli.StringFlag{Name: "color", Usage: "New hex color"},
			&cli.StringFlag{Name: "description", Usage: "New description"},
		},
		Action: labelsUpdateAction,
	}
}

func labelsDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete a repository label",
		ArgsUsage: "<label-id-or-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.YesFlag,
		},
		Action: labelsDeleteAction,
	}
}

func labelsListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	applyRepoOutput(cmd, outputSvc)

	return performListLabels(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo)
}

// performListLabels lists labels for a repository.
func performListLabels(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string) error {
	opts := forgejo_sdk.ListLabelsOptions{}
	labels, err := forgejoSvc.ListRepoLabels(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintLabels(labels)
}

func labelsCreateAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	name := cmd.String("name")
	color := cmd.String("color")
	description := cmd.String("description")

	return performCreateLabel(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, name, color, description)
}

// performCreateLabel creates a repository label.
func performCreateLabel(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, name, color, description string) error {
	label, err := forgejoSvc.CreateRepoLabel(owner, repo, forgejo_sdk.CreateLabelOption{
		Name:        name,
		Color:       color,
		Description: description,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(label)
}

func labelsUpdateAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("label id or name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	id, err := resolveLabelID(forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First())
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	opts := forgejo_sdk.EditLabelOption{}
	changed := false
	if cmd.IsSet("name") {
		name := cmd.String("name")
		opts.Name = &name
		changed = true
	}
	if cmd.IsSet("color") {
		color := cmd.String("color")
		opts.Color = &color
		changed = true
	}
	if cmd.IsSet("description") {
		desc := cmd.String("description")
		opts.Description = &desc
		changed = true
	}
	if !changed {
		return cli.Exit("no changes specified (use --name, --color, or --description)", 1)
	}

	label, err := forgejoSvc.UpdateRepoLabel(cmdCtx.Owner, cmdCtx.Repo, id, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(label)
}

func labelsDeleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("label id or name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	idOrName := cmd.Args().First()

	return performDeleteLabel(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, idOrName)
}

// performDeleteLabel deletes a repository label by ID or name.
func performDeleteLabel(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, idOrName string) error {
	id, err := resolveLabelID(forgejoSvc, owner, repo, idOrName)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if err := forgejoSvc.DeleteRepoLabel(owner, repo, id); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted label %d", id))
}

// resolveLabelID resolves a label id-or-name argument to a numeric label ID.
func resolveLabelID(svc shared.ForgejoService, owner, repo, idOrName string) (int64, error) {
	if id, err := shared.ParseIndex(idOrName); err == nil {
		return id, nil
	}
	return shared.ResolveLabelName(owner, repo, idOrName, svc)
}

// applyRepoOutput applies --output/--fields/--color from the command to the output service.
func applyRepoOutput(cmd *cli.Command, outputSvc output.OutputService) {
	outputSvc.SetFormat(output.Format(cmd.String("output")))
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))
	if cmd.IsSet("color") {
		outputSvc.SetColorMode(cmd.String("color"))
	}
}
