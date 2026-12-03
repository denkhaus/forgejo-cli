# Secrets module — betterleaks scans. betterleaks is a pinned go.mod `tool`
# dependency (version pinned in go.mod, resolved offline via `go tool`) — no
# mise entry by design. Bump with:
#   go get -tool github.com/betterleaks/betterleaks@<version>
#
# Module recipes run with cwd = this module's directory (just/); each recipe
# `cd`s to justfile_directory() first. See the root justfile header for the
# recipe-doc convention.

ROOT := justfile_directory()

# --validation=false makes the no-network guarantee explicit: even if a future
# betterleaks release flips the default, this scan never sends secrets to live
# APIs.
#
# Scan staged changes for secrets (pre-commit hook).
default:
    @cd {{ ROOT }} && go tool github.com/betterleaks/betterleaks git --staged --validation=false --redact --verbose --no-banner
