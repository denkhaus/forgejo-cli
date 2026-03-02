// Package main is the entry point for the forgejo-cli application.
package main

import (
	"os"

	"github.com/denkhaus/forgejo-cli/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		os.Exit(1)
	}
}
