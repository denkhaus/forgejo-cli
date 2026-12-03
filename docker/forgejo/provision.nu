#!/usr/bin/env nu
# Provision the ephemeral Forgejo integration-test instance:
#   1. wait for readiness (host-side /api/healthz poll — authoritative),
#   2. create an admin user + an all-scopes access token,
#   3. write build/itest.env (FORGEJO_URL/TOKEN/OWNER) for `forgejo-test`.
#
# Designed for a freshly-started container (data is wiped on `down -v`), so the
# admin user never pre-exists within one up->down cycle. To re-provision, run
# `just forgejo down` then `just forgejo up` first.

# The user-create command prints a line of exactly this shape, immediately
# followed by the bare token (proven invocation from ../forgejo-sdk/Makefile).
const token_marker = 'Access token was successfully created... '

# Run from the repo root (just recipes execute there). Env vars mirror the bash
# defaults so the existing FORGEJO_PORT/USER/PASSWORD overrides still work.
let compose_file = $'(pwd)/docker/forgejo/docker-compose.yml'
let forgejo_port = ($env.FORGEJO_PORT? | default '3000')
let forgejo_user = ($env.FORGEJO_USER? | default 'root')
let forgejo_password = ($env.FORGEJO_PASSWORD? | default 'changeme123')
let conf = '/data/gitea/conf/app.ini'
let url = $'http://127.0.0.1:($forgejo_port)'
let env_file = $'(pwd)/build/itest.env'

print $'→ waiting for Forgejo at ($url)/api/healthz ...'

# Poll host-side /api/healthz until Forgejo answers 2xx — the authoritative
# readiness gate (the in-container healthcheck is best-effort only).
mut healthy = false
while not $healthy {
    try {
        http get $'($url)/api/healthz'
        $healthy = true
    } catch {
        sleep 1sec
    }
}
print '✓ Forgejo is healthy'

# Create the admin user together with an all-scopes token. `--access-token`
# prints a second line containing the bare token, which we extract below.
let token_name = $'ci-(date now | format date "%s")'
print $'→ creating admin user ($forgejo_user) + access token ...'

let output = (
    ^docker compose -f $compose_file exec -T --user git forgejo
        forgejo admin user create
        --username $forgejo_user
        --password $forgejo_password
        --email $'($forgejo_user)@example.com'
        --admin
        --must-change-password=false
        --access-token
        --access-token-name $token_name
        --access-token-scopes=all
        -c $conf
)

let token_lines = ($output | lines | where ($it | str contains $token_marker))
let token = if ($token_lines | is-empty) {
    ''
} else {
    $token_lines | first | str replace $token_marker '' | str trim
}

if ($token | is-empty) {
    print -e 'ERROR: no token captured — the admin user likely already exists.'
    print -e '       Run just forgejo down then just forgejo up to reset, then re-provision.'
    exit 1
}

# Write env file consumed by `just forgejo test` (sourced via `set -a; . file`).
let env_dir = ($env_file | path dirname)
if not ($env_dir | path exists) {
    mkdir $env_dir
}
# $"..." (not $'...') because the \n escape sequences must be processed.
$"FORGEJO_URL=($url)\nFORGEJO_TOKEN=($token)\nFORGEJO_OWNER=($forgejo_user)\n"
    | save -f $env_file
^chmod 600 $env_file

print $'✓ provisioned -> ($env_file) [owner: ($forgejo_user)]'
