#!/usr/bin/env nu

# Wait for the review-agent run matching the current HEAD to finish and post its
# full review on a PR, then print the review to stdout.
#
# Readiness keys off the review-agent ACTIONS RUN whose `commit` == the current
# HEAD sha (git rev-parse HEAD) — NOT the newest comment. A comment carries no
# notion of which commit it reviewed, so the prior comment-based design raced:
# on a PR that already had a review, `review-wait` printed "review already
# present" and exited immediately instead of waiting for the NEW review-agent run
# after a push. A run's `commit` field is exactly the PR head sha that triggered
# it, so matching on it makes the wait robust to stale reviews, in-place edits,
# and scaffold-then-edit. Tracked in #136.
#
# Mirrors scripts/ci_wait.nu's run-based pattern, but matches the run by HEAD sha
# rather than just "latest run on the PR" (a still-in-flight previous push's run
# could otherwise satisfy a latest-only check).
#
# Usage (usually via `just review-wait`, but runnable directly):
#   nu scripts/review_wait.nu 91                 # HEAD auto-resolved via git rev-parse HEAD
#   nu scripts/review_wait.nu 91 e620718d1441..  # explicit head sha (full or short; short resolved via git)
#
# Exit 0 once the review-agent run for HEAD succeeds and its review is printed;
# exit 1 on run failure or timeout.
#
# Params:
#   pr    PR (or issue) number whose review-agent run to watch            [required]
#   head  PR head sha to match runs against; "" = git rev-parse HEAD. Pass it
#         explicitly (full 40-char sha needs no git) when review-wait is run off
#         the PR branch, where the local HEAD ≠ the PR head.
#
# Optional env:
#   REVIEW_MINLEN=1500   body length a comment needs to count as a full review
#                        (post-success fill wait only — readiness is run-based)
#   REVIEW_POLL=20       seconds between polls
#   REVIEW_TIMEOUT=900   give up after this many seconds (exit 1)

# Newest comment {id, len, body} on the PR, or zeroes on error/empty.
def newest-comment [pr: int] {
    let cs = try { forgejo --no-hints issue comment list $pr --output json | from json } catch { [] }
    if ($cs | is-empty) { return {id: 0, len: 0, body: ""} }
    let maxid = ($cs.id | math max)
    let body = ($cs | where id == $maxid | get body | first | default "")
    { id: $maxid, len: ($body | str length), body: $body }
}

# Resolve the PR head sha to match runs against.
#   - ""        → git rev-parse HEAD (the default; review-wait runs on the PR branch)
#   - full sha  → used verbatim (no git needed — handles off-branch/remote cases)
#   - short/ref → resolved to the full sha via git rev-parse
def resolve-head [head?: string] {
    if ($head | is-not-empty) and ($head | str length) == 40 {
        return $head
    }
    if (which git | is-empty) {
        print --stderr "git not on PATH — pass the full 40-char PR head sha as the 2nd arg"
        exit 1
    }
    let rev = if ($head | is-empty) { "HEAD" } else { $head }
    let sha = try { git rev-parse $rev | str trim } catch { null }
    if ($sha | is-empty) {
        print --stderr $"could not resolve git ref ($rev) — pass the full 40-char PR head sha as the 2nd arg"
        exit 1
    }
    $sha
}

# Poll the newest comment until it reaches minlen, or cap seconds elapse. The
# review-agent edits its scaffold comment in place as its run finishes; this
# absorbs the brief lag between run-success and the in-place edit landing.
# Returns the newest comment {id, len, body} (filled, or best-effort if it never
# fills within cap).
def wait-for-filled [pr: int, minlen: int, cap: int] {
    let tick = 3
    mut waited = 0
    mut snap = (newest-comment $pr)
    while $waited < $cap {
        if $snap.len >= $minlen { return $snap }
        sleep ($tick * 1sec)
        $waited = $waited + $tick
        $snap = (newest-comment $pr)
    }
    if $snap.len < $minlen {
        print --stderr $"  note: review-agent run succeeded but newest comment id=($snap.id) len=($snap.len) is short of ($minlen) — printing best-effort; verify with: just review-show ($pr)"
    }
    $snap
}

def main [
    pr: int               # PR (or issue) number whose review-agent run to watch
    head?: string = ""    # PR head sha to match; "" = git rev-parse HEAD
] {
    let head_sha = (resolve-head $head)
    let head_short = ($head_sha | str substring 0..12)

    let minlen  = ($env.REVIEW_MINLEN?  | default "1500" | into int)
    let poll    = ($env.REVIEW_POLL?    | default "20"   | into int)
    let timeout = ($env.REVIEW_TIMEOUT? | default "900"  | into int)

    if (which forgejo | is-empty) {
        print --stderr "forgejo CLI not on PATH (installed + logged in?)"
        exit 1
    }

    print --stderr $"watching PR #($pr) — waiting for review-agent run with commit ($head_short)"

    mut elapsed = 0
    mut status = "?"
    mut run_num = 0
    let terminal = ["success" "failure" "failed" "cancelled" "canceled" "skipped" "error"]

    while $elapsed < $timeout {
        # Find the newest review-agent run on this PR whose commit == HEAD.
        let run = (try {
            # --head-sha narrows server-side to runs for this commit; --all
            # paginates every matching run. The commit filter keeps the set tiny,
            # so this is cheap (unlike --all alone, which paginated the whole
            # repo) AND complete: a re-run-heavy commit (>5 runs/page) can't fall
            # off page 1. workflow/ref stay client-side (no --workflow flag).
            forgejo --no-hints actions runs list --head-sha $head_sha --all --output json
            | from json
            | where workflow == "review-agent.yml" and ref == $"#($pr)"
            | sort-by num --reverse
            | first
        } catch {
            null
        })

        if $run == null {
            print --stderr $"  waiting: no review-agent run for HEAD ($head_short) on PR #($pr) yet — ($elapsed)s/($timeout)s"
            sleep ($poll * 1sec)
            $elapsed = $elapsed + $poll
            continue
        }

        $run_num = ($run.num? | default 0 | into int)
        $status = ($run.status? | default "?")

        if ($status in $terminal) {
            if $status == "success" {
                # Run finished — the review-agent edits its scaffold comment in
                # place around the same instant; wait briefly for it to fill, then
                # print it to stdout (the review-wait contract).
                let review = (wait-for-filled $pr $minlen 60)
                print --stderr $"review ready: PR #($pr) review-agent run #($run_num) ($status) comment id=($review.id) len=($review.len) — ($elapsed)s"
                print $review.body
                exit 0
            }
            print --stderr $"review-agent run #($run_num) on PR #($pr) did not complete: status=($status) — no full review posted"
            print --stderr $"inspect manually:  just review-show ($pr)"
            exit 1
        }

        print --stderr $"  waiting: review-agent run #($run_num) status=($status) — ($elapsed)s/($timeout)s"
        sleep ($poll * 1sec)
        $elapsed = $elapsed + $poll
    }

    print --stderr $"TIMEOUT after ($timeout)s: review-agent run #($run_num) status=($status) on PR #($pr) HEAD ($head_short)"
    print --stderr $"inspect manually:  just review-show ($pr)"
    exit 1
}
