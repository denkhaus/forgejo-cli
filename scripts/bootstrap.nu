#!/usr/bin/env nu
# Enforce the project toolchain — the `just bootstrap` gate.
#
# Red (exit 1) on the first unmet requirement; green only when the whole
# mise configuration is live: git repo, declared tools, resolved binaries,
# installed hooks. Idempotent — safe to rerun anytime.
#
# forgejo-cli deviations from the bootstrap default, both documented in
# AGENTS.md:
#   * betterleaks is NOT mise-managed — it is a pinned go.mod `tool`
#     dependency invoked via `go tool`, so the check verifies that instead.
#   * versions are pinned (not @latest) for reproducible CI.

# The [tools] keys mise.toml must declare, mapped to the binary each
# resolves and the flag that prints its version.
const required = {
    "go": {bin: "go", version-flag: "version"}
    "just": {bin: "just", version-flag: "--version"}
    "github:golangci/golangci-lint": {bin: "golangci-lint", version-flag: "--version"}
    "github:evilmartians/lefthook": {bin: "lefthook", version-flag: "version"}
    "github:nushell/nushell": {bin: "nu", version-flag: "--version"}
    "cargo:seeds": {bin: "seeds", version-flag: "--version"}
    "cargo:mulch": {bin: "mulch", version-flag: "--version"}
}

def fail [msg: string] {
    print -e $"(ansi red)bootstrap ✗(ansi reset) ($msg)"
    exit 1
}

def main [] {
    if ((git rev-parse --git-dir | complete).exit_code != 0) {
        fail "not a git repo — run `git init` first"
    }

    if not ('mise.toml' | path exists) {
        fail "mise.toml missing — this project declares no enforced toolchain"
    }

    # One-shot onboarding: install mise via mise.run when it is not on PATH,
    # then make it resolvable for the rest of this script.
    if ((which mise | is-empty) and (not ($nu.home-path | path join .local bin mise | path exists))) {
        print "mise not found on PATH — installing via mise.run..."
        curl -LsSf https://mise.run | sh
        print "mise installed to ~/.local/bin/mise — activate it once: eval \"$(mise activate zsh)\" in ~/.zshrc"
    }
    $env.PATH = ($env.PATH | prepend ($env.HOME | path join '.local' 'bin'))

    let declared = (open mise.toml | get tools? | default {})
    let missing = ($required | columns | where {|tool| $tool not-in ($declared | columns) })
    if ($missing | is-not-empty) {
        fail $"mise.toml [tools] missing: ($missing | str join ', ')"
    }

    mise install

    for tool in ($required | columns) {
        let spec = ($required | get $tool)
        let bin = ($spec | get bin)
        let resolved = (mise which $bin | complete)
        if ($resolved.exit_code != 0) or ($resolved.stdout | is-empty) {
            fail $"($tool) declared but '($bin)' does not resolve — run `mise install` and check the backend name"
        }
        let version = (mise exec -- $bin $spec.version-flag | complete)
        let ok = ($version.exit_code == 0) and ($version.stdout | is-not-empty)
        let ver = if $ok {
            $version.stdout | str trim | lines | first
        } else {
            "unknown"
        }
        print $"(ansi green)✓(ansi reset) ($tool) → ($resolved.stdout | str trim) \(($ver)\)"
    }

    # betterleaks: pinned go.mod `tool` dependency (no mise entry by design).
    # `go tool` resolves the pinned version offline from the module cache.
    let leaks = (go tool github.com/betterleaks/betterleaks --version | complete)
    if ($leaks.exit_code != 0) {
        fail "betterleaks (go.mod tool) does not resolve — run `go mod download` and check the go.mod tool directive"
    }
    print $"(ansi green)✓(ansi reset) betterleaks \(go.mod tool\) → ($leaks.stdout | str trim | lines | first)"

    lefthook install
    print $"(ansi green)bootstrap ✓(ansi reset) toolchain enforced, git hooks installed."
}
