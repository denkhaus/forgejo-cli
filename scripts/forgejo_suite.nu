#!/usr/bin/env nu
# Full integration suite against a fresh ephemeral Forgejo:
# up -> provision -> test -> down (the down step always runs, also on failure —
# the bash `trap EXIT` of the previous justfile implementation).

# The down step wipes the instance and the env file; it must never mask the
# suite's own exit code.
def with-down [body: closure] {
    try { do $body } catch { |err|
        print -e $"(ansi red)suite failed:(ansi reset) ($err.msg)"
        just forgejo down
        exit 1
    }
    just forgejo down
}

with-down {
    just forgejo up
    just forgejo provision
    just forgejo test
}
