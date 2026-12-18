// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"
)

// LabelActionKind identifies the one operation an issue/pr `label` call runs.
type LabelActionKind int

const (
	// LabelActionSet replaces every label with the --set list.
	LabelActionSet LabelActionKind = iota
	// LabelActionTransition removes --from, adds --to and applies the extra
	// --add/--remove labels in one replacement per resource.
	LabelActionTransition
	// LabelActionBatch applies --add and/or --remove to the current labels.
	LabelActionBatch
)

// LabelAction is the action-flag combination of one issue/pr `label` call.
// ParseLabelAction only returns it validated: the flags describe exactly one
// operation and do not contradict each other.
type LabelAction struct {
	Kind LabelActionKind

	// Set, Add and Remove are the raw flag values (comma-separated lists).
	Set    string
	Add    string
	Remove string
	// From and To are the trimmed transition flags.
	From string
	To   string
}

// LabelFlags returns the flags of the issue/pr `label` commands: --repo plus
// the five action flags ParseLabelAction validates.
func LabelFlags() []cli.Flag {
	return []cli.Flag{
		RepoFlag,
		&cli.StringFlag{
			Name:  "add",
			Usage: "Labels to add (comma-separated, by name or ID)",
		},
		&cli.StringFlag{
			Name:  "remove",
			Usage: "Labels to remove (comma-separated, by name or ID); a label in both --add and --remove ends up removed",
		},
		&cli.StringFlag{
			Name:  "set",
			Usage: "Replace all labels (comma-separated, by name or ID); cannot be combined with --add, --remove, --from or --to",
		},
		&cli.StringFlag{
			Name:  "from",
			Usage: "Label to remove in atomic transition (requires --to; may carry extra --add/--remove labels)",
		},
		&cli.StringFlag{
			Name:  "to",
			Usage: "Label to add in atomic transition (requires --from)",
		},
	}
}

// ParseLabelAction reads the action flags of an issue/pr `label` command and
// validates them as one operation, before anything touches the server:
//
//   - --set replaces every label, so it excludes each other action flag.
//   - --from and --to belong together: one without the other is an error
//     (#160). Whitespace-only counts as unset.
//   - A transition may carry extra --add/--remove labels, but it must not add
//     what --from removes nor remove what --to adds.
//   - At least one action flag is required.
func ParseLabelAction(cmd *cli.Command) (*LabelAction, error) {
	action := &LabelAction{
		Set:    cmd.String("set"),
		Add:    cmd.String("add"),
		Remove: cmd.String("remove"),
		From:   strings.TrimSpace(cmd.String("from")),
		To:     strings.TrimSpace(cmd.String("to")),
	}
	if err := action.validate(); err != nil {
		return nil, err
	}
	return action, nil
}

func (a *LabelAction) validate() error {
	if a.Set != "" {
		a.Kind = LabelActionSet
		return a.validateSet()
	}

	switch {
	case a.From != "" && a.To == "":
		return errors.New("--to is required when using --from")
	case a.From == "" && a.To != "":
		return errors.New("--from is required when using --to")
	case a.From != "":
		a.Kind = LabelActionTransition
		return a.validateTransition()
	}

	if len(ParseIDList(a.Add)) == 0 && len(ParseIDList(a.Remove)) == 0 {
		return errors.New("no label action specified (use --add, --remove, --set, or --from/--to)")
	}
	a.Kind = LabelActionBatch
	return nil
}

// validateSet rejects every other action flag next to --set. --set replaces
// every label, which contradicts each of them, so they are an error here
// instead of being silently dropped in favour of --set.
func (a *LabelAction) validateSet() error {
	others := make([]string, 0, 4)
	if len(ParseIDList(a.Add)) > 0 {
		others = append(others, "--add")
	}
	if len(ParseIDList(a.Remove)) > 0 {
		others = append(others, "--remove")
	}
	if a.From != "" {
		others = append(others, "--from")
	}
	if a.To != "" {
		others = append(others, "--to")
	}
	if len(others) > 0 {
		return fmt.Errorf("cannot use --set together with %s", strings.Join(others, ", "))
	}
	return nil
}

// validateTransition rejects a transition that contradicts its own extra
// labels: adding the --from label would undo the removal, removing the --to
// label would undo the addition. Redundant forms (--add naming --to,
// --remove naming --from) are harmless and stay allowed. Names compare
// case-insensitively, like the label resolvers.
func (a *LabelAction) validateTransition() error {
	if containsLabelRef(ParseIDList(a.Add), a.From) {
		return fmt.Errorf("--add must not contain the --from label %q: the transition removes it", a.From)
	}
	if containsLabelRef(ParseIDList(a.Remove), a.To) {
		return fmt.Errorf("--remove must not contain the --to label %q: the transition adds it", a.To)
	}
	return nil
}

// containsLabelRef reports whether refs holds name, case-insensitively.
func containsLabelRef(refs []string, name string) bool {
	return slices.ContainsFunc(refs, func(ref string) bool {
		return strings.EqualFold(ref, name)
	})
}
