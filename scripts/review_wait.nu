#!/usr/bin/env nu

# Wait for review-bot's structured PR review matching the current HEAD, then
# print the review body to stdout.
#
# Readiness keys off the PR REVIEW whose commit_id == HEAD sha (authored by
# review-bot) — NOT the review-agent Actions run, and NOT the newest comment.
# A structured review is SHA-pinned via commit_id, so a stale review from a
# prior push can never satisfy the wait (the #136 race class). And a structured
# review is a single POST with no scaffold-then-edit lag, so there is no
# comment-fill wait either.
#
# This supersedes the prior Actions-run-match design (which itself fixed the
# original comment-based race, #136/#139). Now that the review-agent posts
# structured reviews (posting_mode: review, PR #146 / ADR 0005), the review
# itself is the readiness signal — the run is no longer needed as a proxy.
#
# Usage (usually via `just review-wait`, but runnable directly):
#   nu scripts/review_wait.nu 91                 # HEAD auto-resolved via git rev-parse HEAD
#   nu scripts/review_wait.nu 91 e620718d1441..  # explicit head sha (full or short; short resolved via git)
#
# Exit 0 once review-bot's review for HEAD is found and printed; exit 1 on
# timeout. The review body (which carries the VERDICT) goes to stdout — callers
# decide what to do with it; this script does not gate on the verdict.
#
# Params:
#   pr    PR number whose review to watch                                  [required]
#   head  PR head sha to match reviews against; "" = git rev-parse HEAD.
#         Pass it explicitly (full 40-char sha needs no git) when review-wait
#         is run off the PR branch, where local HEAD ≠ the PR head.
#
# Optional env:
#   REVIEW_BOT=review-bot   login whose review counts (the structured-review author)
#   REVIEW_POLL=20          seconds between polls
#   REVIEW_TIMEOUT=900      give up after this many seconds (exit 1)

# Resolve the PR head sha to match reviews against.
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

# Newest review-bot review on the PR pinned to the given head sha, or null.
# commit_id is the SHA the review was posted against (review-bot posts with
# commit_id = PR head at review time), so this is an exact, race-free match.
def head-review [pr: int, head_sha: string, bot: string] {
    let reviews = (try {
        forgejo --no-hints pr reviews $pr --all --output json | from json
    } catch {
        []
    })
    if ($reviews | is-empty) { return null }
    try {
        $reviews
        | where { |r| $r.commit_id? == $head_sha and ($r.user?.login? | default "") == $bot }
        | sort-by id --reverse
        | first
    } catch {
        null
    }
}

def main [
    pr: int               # PR number whose review to watch
    head?: string = ""    # PR head sha to match; "" = git rev-parse HEAD
] {
    let head_sha = (resolve-head $head)
    let head_short = ($head_sha | str substring 0..12)

    let bot     = ($env.REVIEW_BOT?     | default "review-bot")
    let poll    = ($env.REVIEW_POLL?    | default "20"  | into int)
    let timeout = ($env.REVIEW_TIMEOUT? | default "900" | into int)

    if (which forgejo | is-empty) {
        print --stderr "forgejo CLI not on PATH (installed + logged in?)"
        exit 1
    }

    print --stderr $"watching PR #($pr) — waiting for review-bot review pinned to ($head_short)"

    mut elapsed = 0
    mut review_id = 0

    while $elapsed < $timeout {
        let review = (head-review $pr $head_sha $bot)

        if $review != null {
            $review_id = ($review.id? | default 0)
            let state = ($review.state? | default "?")
            let body = ($review.body? | default "")
            print --stderr $"review ready: PR #($pr) review id=($review_id) state=($state) commit=($head_short) len=($body | str length) — ($elapsed)s"
            print $body
            exit 0
        }

        print --stderr $"  waiting: no review-bot review for HEAD ($head_short) on PR #($pr) yet — ($elapsed)s/($timeout)s"
        sleep ($poll * 1sec)
        $elapsed = $elapsed + $poll
    }

    print --stderr $"TIMEOUT after ($timeout)s: no review-bot review for HEAD ($head_short) on PR #($pr) last seen id=($review_id)"
    print --stderr $"inspect manually:  forgejo pr reviews ($pr) --all"
    exit 1
}
