#!/usr/bin/env nu

# Wait for the review-agent to finish and post its full review on a PR, then print it.
#
# The review-agent (review-agent.yml) fires on every PR push. It posts a comment
# immediately as a scaffold (~700-800 bytes: title + an unchecked plan) and EDITS
# that same comment id to the full review (~3-4 KB: verdict + bugs/security/
# conventions/nits) once its Actions run reaches `success` (~2-3 min). This script
# blocks until the newest comment on the PR is "filled in" past REVIEW_MINLEN bytes,
# then prints it to stdout.
#
# Usage (usually via `just review-wait`, but runnable directly):
#   nu scripts/review_wait.nu 91            # wait for the next review after now
#   nu scripts/review_wait.nu 91 4160       # wait for the first comment after id 4160
#   nu scripts/review_wait.nu 91 4160 159   # ...and report Actions run #159's status
#
# Params:
#   pr    PR (or issue) number whose comments to watch            [required]
#   base  capture point: "" = newest comment at start (id + len); a number = ignore
#         comments with id <= it. Readiness = newest comment filled past REVIEW_MINLEN
#         AND newer than the baseline OR the same comment grown (in-place edit).
#   run   optional Actions run number to report status for (find it via
#         `forgejo actions runs list --all`). Readiness still keys off the
#         filled-in comment, which coincides with the run reaching `success`.
#
# Optional env:
#   REVIEW_MINLEN=1500   body length at which a comment counts as a full review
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

# Human-readable status of the given run, or of the latest pull_request run if 0.
def run-status [run: int] {
    try {
        let runs = (forgejo --no-hints actions runs list --all --output json | from json)
        let chosen = if $run > 0 {
            $runs | where num == $run | first
        } else {
            $runs | where event == "pull_request" | first
        }
        let prefix = if $run > 0 { "run" } else { "latest PR run" }
        $"($prefix) #($chosen.num) ($chosen.status)"
    } catch {
        "?"
    }
}

def main [
    pr: string            # PR (or issue) number whose comments to watch
    base?: string = ""    # "" = newest comment at start (auto: same-id growth counts as ready); <id> = wait for a strictly newer comment
    run?: string = ""     # optional Actions run number to report status for
] {
    let pr_i  = ($pr | into int)
    let base_i = if ($base | is-empty) { 0 } else { $base | into int }
    let run_i  = if ($run  | is-empty) { 0 } else { $run  | into int }

    let minlen  = ($env.REVIEW_MINLEN?  | default "1500" | into int)
    let poll    = ($env.REVIEW_POLL?    | default "20"   | into int)
    let timeout = ($env.REVIEW_TIMEOUT? | default "900"  | into int)

    if (which forgejo | is-empty) {
        print --stderr "forgejo CLI not on PATH (installed + logged in?)"
        exit 1
    }

    # baseline = {id, len, strict}. Two modes:
    #   - auto (base=""): strict=false. Readiness = newest comment filled past
    #     REVIEW_MINLEN AND (newer than baseline OR the SAME comment grown). The
    #     review-agent EDITS its scaffold in place (same id), so keying only on
    #     id > baseline.id never fired — that was the hang bug.
    #   - explicit (base=<id>): strict=true. Readiness = a strictly NEWER comment id
    #     filled past REVIEW_MINLEN — use this to skip an already-complete review when
    #     waiting for a re-review after a push.
    let baseline = if $base_i == 0 {
        let now = (newest-comment $pr_i)
        # Race fix: if the newest comment at start is ALREADY a filled review,
        # report it immediately (the review-agent posted before we started waiting).
        if $now.id > 0 and $now.len >= $minlen {
            print --stderr $"review already present: PR #($pr_i) comment id=($now.id) len=($now.len)"
            print $now.body
            exit 0
        }
        print --stderr $"watching PR #($pr_i) — baseline comment id=($now.id) len=($now.len)"
        { id: $now.id, len: $now.len, strict: false }
    } else {
        # Race fix: if the newest comment at start is ALREADY a filled review,
        # report it immediately (the review-agent posted before we started waiting).
        # Same check as auto-mode, but using the explicit baseline.
        let now = (newest-comment $pr_i)
        if $now.id > 0 and $now.len >= $minlen and $now.id > $base_i {
            print --stderr $"review already present: PR #($pr_i) comment id=($now.id) len=($now.len)"
            print $now.body
            exit 0
        }
        print --stderr $"watching PR #($pr_i) — waiting for a comment with id > ($base_i)"
        { id: $base_i, len: 0, strict: true }
    }

    mut elapsed = 0
    mut last = { id: 0, len: 0, body: "" }
    mut rst = "?"

    while $elapsed < $timeout {
        let snap = (newest-comment $pr_i)
        $last = $snap
        $rst = (run-status $run_i)

        let grew = (if $baseline.strict {
            $snap.id > $baseline.id
        } else {
            $snap.id > $baseline.id or ($snap.id == $baseline.id and $snap.len > $baseline.len)
        })
        if $grew and $snap.len >= $minlen {
            print --stderr $"review ready: PR #($pr_i) comment id=($snap.id) len=($snap.len) — ($rst), ($elapsed)s"
            print $snap.body
            exit 0
        }

        print --stderr $"  waiting: newest=($snap.id) len=($snap.len) need=($minlen) baseline id=($baseline.id) len=($baseline.len); ($rst) — ($elapsed)s/($timeout)s"
        sleep ($poll * 1sec)
        $elapsed = $elapsed + $poll
    }

    print --stderr $"TIMEOUT after ($timeout)s: PR #($pr_i) newest=($last.id) len=($last.len) — ($rst)"
    print --stderr $"inspect manually:  forgejo actions runs list --all   |   just review-show ($pr_i)"
    exit 1
}
