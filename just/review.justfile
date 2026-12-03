# Review module — PR review and CI pipeline waits, backed by scripts/*.nu.
# The waits poll the Forgejo API via the installed forgejo CLI.
#
# Module recipes run with cwd = this module's directory (just/); each recipe
# `cd`s to justfile_directory() first. See the root justfile header for the
# recipe-doc convention.

ROOT := justfile_directory()

# Usage overview for this module (its recipes all take arguments).
default:
    @just --list --justfile {{ justfile() }}

# Print the body of the newest structured PR review on a PR.
show pr:
    @cd {{ ROOT }} && nu scripts/review_show.nu '{{ pr }}'

# Wait for the structured PR review matching HEAD, then print it
# (env: REVIEW_BOT, REVIEW_POLL, REVIEW_TIMEOUT).
wait pr head="":
    @cd {{ ROOT }} && nu scripts/review_wait.nu '{{ pr }}' '{{ head }}'

# Wait for the CI pipeline (ci.yml) on a PR — exit 0 on success
# (env: CI_POLL, CI_TIMEOUT).
ci pr:
    @cd {{ ROOT }} && nu scripts/ci_wait.nu '{{ pr }}'
