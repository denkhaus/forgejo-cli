# Forgejo module — lifecycle of the ephemeral Forgejo integration-test
# instance (docker compose). The full suite runs up -> provision -> test ->
# down; the down step always runs, even when the suite fails.
#
# Module recipes run with cwd = this module's directory (just/); each recipe
# `cd`s to justfile_directory() first. See the root justfile header for the
# recipe-doc convention.

ROOT := justfile_directory()

# Full integration suite against a fresh ephemeral Forgejo (down always runs).
default:
    @cd {{ ROOT }} && nu scripts/forgejo_suite.nu

# Start the ephemeral Forgejo integration-test instance (docker compose).
up:
    @cd {{ ROOT }} && docker compose -f docker/forgejo/docker-compose.yml up -d

# Provision the instance: admin user + ephemeral token -> build/itest.env.
provision:
    @cd {{ ROOT }} && nu docker/forgejo/provision.nu

# Run the integration tests against the running instance (sources build/itest.env).
test:
    @cd {{ ROOT }} && nu scripts/forgejo_test.nu

# Stop and wipe the ephemeral instance; remove the env file.
down:
    @cd {{ ROOT }} && docker compose -f docker/forgejo/docker-compose.yml down -v
    @cd {{ ROOT }} && rm -f build/itest.env
