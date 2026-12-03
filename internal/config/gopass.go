package config

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// gopassDirective marks a config value that must be resolved through gopass.
	// Supported in the config file as a quoted string or as an unquoted YAML tag:
	//
	//	token: "!gopass show -o group/entry"   (quoted string form)
	//	token: !gopass show -o group/entry     (unquoted tag form)
	//
	// Everything after the directive is passed verbatim to the gopass binary.
	gopassDirective = "!gopass"

	// gopassTag is the YAML tag yaml.v3 assigns to unquoted gopass directives.
	gopassTag = "!gopass"
)

// runGopass executes gopass with the given arguments and returns its stdout
// (the secret). Stderr is captured for error context only — gopass
// writes secrets to stdout, so it never carries secret material. Tests swap
// this var to avoid depending on a real password store.
var runGopass = func(args []string) (string, error) {
	cmd := exec.Command("gopass", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("%w: %s", err, msg)
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// resolveFileToken returns the effective token for a file-config token value.
// Values carrying the gopass directive are resolved by invoking the gopass
// binary; anything else is returned unchanged. Errors never include the
// resolved secret.
func resolveFileToken(token string) (string, error) {
	args, ok := strings.CutPrefix(token, gopassDirective+" ")
	if !ok {
		return token, nil
	}

	fields := strings.Fields(args)
	if len(fields) == 0 {
		return "", fmt.Errorf("gopass directive is missing arguments (expected e.g. %q)", gopassDirective+" show -o group/entry")
	}

	secret, err := runGopass(fields)
	if err != nil {
		return "", fmt.Errorf("executing gopass %s: %w", strings.Join(fields, " "), err)
	}
	if secret == "" {
		return "", fmt.Errorf("gopass %s returned an empty secret", strings.Join(fields, " "))
	}
	return strings.TrimSpace(secret), nil
}

// normalizeGopassTags rewrites YAML gopass tags into the uniform string form.
// YAML parses an unquoted `!gopass ...` value as a custom tag, and decoding it
// straight into a struct would silently drop the directive marker. Walking the
// node tree first makes both spellings equivalent before struct decoding.
func normalizeGopassTags(node *yaml.Node) {
	if node.Kind != yaml.ScalarNode {
		for _, child := range node.Content {
			normalizeGopassTags(child)
		}
		return
	}
	if node.Tag == gopassTag {
		node.Tag = "!!str"
		if !strings.HasPrefix(node.Value, gopassDirective+" ") {
			node.Value = gopassDirective + " " + node.Value
		}
	}
}
