package output

import "github.com/urfave/cli/v3"

// ApplyOutput wires the common list-command output flags (--output, --fields,
// --color) from cmd onto out. Centralising this keeps format-aware commands from
// drifting — e.g. forgetting to honor --color (pr/inspect did). Call this in
// every format-aware list/view command after parsing the command context.
func ApplyOutput(cmd *cli.Command, out OutputService) {
	out.SetFormat(Format(cmd.String("output")))
	out.SetFields(ParseFields(cmd.String("fields")))
	if cmd.IsSet("color") {
		out.SetColorMode(cmd.String("color"))
	}
}
