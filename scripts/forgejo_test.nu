#!/usr/bin/env nu
# Run the integration tests against a running ephemeral Forgejo instance.
# Requires build/itest.env (written by the provision step) and sources
# FORGEJO_URL/FORGEJO_TOKEN/FORGEJO_OWNER from it for `go test -tags=integration`.
#
# Run `just forgejo up && just forgejo provision` first.

let env_file = 'build/itest.env'
if (not ($env_file | path exists)) {
    print -e "build/itest.env missing — run 'just forgejo up && just forgejo provision' first"
    exit 1
}

# source build/itest.env: KEY=VALUE lines become process env for go test
for line in (open --raw $env_file | lines | where {|l| ($l | str trim) != '' and (not ($l | str starts-with '#')) }) {
    # values may legally contain '=' (tokens are long random strings) — split
    # on the FIRST '=' only and rejoin the rest
    let parts = ($line | split row '=')
    let key = ($parts | first | str trim)
    let val = ($parts | skip 1 | str join '=' | str trim)
    load-env { ($key): $val }
}

go test -tags=integration ./tests/integration/...
