package main

import (
	"github.com/denkhaus/forgejo-cli/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		// Error is already printed by the CLI
	}
}
