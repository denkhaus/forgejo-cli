#!/usr/bin/env nu

# Wait for the CI pipeline (ci.yml) on a PR to reach a terminal status, then report.
#
# Both this script and review_wait.nu wait on an Actions RUN, not a comment. The
# difference is WHICH run: this one takes the latest ci.yml run on the PR;
# review_wait.nu matches the review-agent run whose commit == HEAD, so a stale
# review from a prior push can't satisfy it (see #136).
# If the run is already done when invoked, it reports immediately.
#
# Usage (usually via `just review ci`, but runnable directly):
#   nu scripts/ci_wait.nu 96            # wait for the latest ci.yml run on PR #96
#
# Exit 0 if CI succeeds, 1 on failure/timeout.
#
# Optional env:
#   CI_POLL=20       seconds between polls
#   CI_TIMEOUT=900   give up after this many seconds (exit 1)

def main [pr: int] {
    let poll = ($env.CI_POLL? | default "20" | into int)
    let timeout = ($env.CI_TIMEOUT? | default "900" | into int)

    if (which forgejo | is-empty) {
        print --stderr "forgejo CLI not on PATH (installed + logged in?)"
        exit 1
    }

    mut elapsed = 0
    mut status = "?"
    mut run_num = 0

    while $elapsed < $timeout {
        # Find the latest ci.yml run on this PR.
        let run = (try {
            forgejo --no-hints actions runs list --all --output json
            | from json
            | where workflow == "ci.yml" and ref == $"#($pr)"
            | sort-by num --reverse
            | first
        } catch {
            null
        })

        if $run == null {
            print --stderr $"  waiting: no ci.yml run on PR #($pr) yet — ($elapsed)s/($timeout)s"
            sleep ($poll * 1sec)
            $elapsed = $elapsed + $poll
            continue
        }

        $run_num = ($run.num? | default 0 | into int)
        $status = ($run.status? | default "?")
        let terminal = ["success" "failure" "failed" "cancelled" "canceled" "skipped" "error"]

        if ($status in $terminal) {
            print $"CI ci.yml run #($run_num) on PR #($pr): status=($status) — ($elapsed)s"
            if $status == "success" { exit 0 } else { exit 1 }
        }

        print --stderr $"  waiting: ci.yml run #($run_num) status=($status) — ($elapsed)s/($timeout)s"
        sleep ($poll * 1sec)
        $elapsed = $elapsed + $poll
    }

    print --stderr $"TIMEOUT after ($timeout)s: ci.yml run #($run_num) status=($status) on PR #($pr)"
    print --stderr $"inspect manually:  forgejo actions runs view ($run_num)"
    exit 1
}
