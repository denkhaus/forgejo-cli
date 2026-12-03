#!/usr/bin/env nu

# Stop hook (Nushell): nudge Claude when a NEW review-agent review lands on an open PR.
#
# Wired from .claude/settings.json (Stop event). On each stop it (throttled) lists
# open PRs, finds the newest review-agent comment on each (body contains the
# "Claude finished" signature), and if one has an id higher than the
# last-acknowledged marker it asks Claude to keep going via a decision:block + reason.
#
# Design:
#   - Loop-safe: blocks at most ONCE per review comment id. The marker (highest
#     seen id) is persisted to disk BEFORE the block is emitted, and the block is
#     suppressed if that persist failed — so a write error can never loop.
#   - Fail-open: the whole body is wrapped in try/catch; ANY error -> exit 0 (the
#     hook never blocks a stop on its own failure).
#   - Throttled: polls the Forgejo API at most once per REVIEW_HOOK_MIN_INTERVAL
#     seconds (default 60); a stop inside the window exits after one state-file read.
#   - First-run seed: the very first run (or a deleted state file) seeds the marker
#     to the current max review id WITHOUT blocking — so we never fire on stale
#     reviews, and lower-id reviews aren't permanently eclipsed. Trade-off: a review
#     that landed before the first run is not surfaced (acceptable for the
#     interactive single-PR flow; steady state surfaces every new review normally).
#
# The marker tracks the single highest review id across all open PRs (global, not
# per-PR). In steady state each new review gets a globally-higher id, so this works
# for the usual one-PR-at-a-time flow.
#
# State lives outside the repo (cache dir) so it is never committed.

def main [] {
    try {
        let min_interval = ($env.REVIEW_HOOK_MIN_INTERVAL? | default "60" | into int)
        let cache_root = ($env.XDG_CACHE_HOME? | default $"($env.HOME? | default '/tmp')/.cache")
        let state_dir = $"($cache_root)/forgejo-cli-review-hook"
        let state_file = $"($state_dir)/state"

        # Ensure the cache dir exists; fail open if it can't be made.
        if not (try { mkdir $state_dir; true } catch { false }) { exit 0 }

        # State file = two lines: <last_seen_id> <unix-secs>. Defaults to 0/0 on any anomaly.
        let state = (try { open $state_file | lines } catch { [] })
        let marker = (try { $state | get 0 | into int } catch { 0 })
        let last_checked = (try { $state | get 1 | into int } catch { 0 })

        let now = (date now | format date "%s" | into int)

        # Throttle: skip the poll entirely if we checked recently.
        if ($now - $last_checked) < $min_interval { exit 0 }

        # Fail open if the forgejo CLI is unavailable.
        if (which forgejo | is-empty) { exit 0 }

        # 5 highest-numbered (newest) open PRs, independent of the API's sort order.
        let prs = (try {
            forgejo --no-hints pr list --state open --output json | from json
                | get number | each { into int } | sort | last 5
        } catch { [] })

        # Persist the check timestamp even when nothing is open, so the throttle holds.
        if ($prs | is-empty) {
            try { $"($marker)\n($now)\n" | save --force $state_file }
            exit 0
        }

        # Newest review-agent comment id per open PR (max id among "Claude finished" comments).
        let reviews = ($prs | each { |pr|
            let rid = (try {
                let cs = (forgejo --no-hints issue comment list $pr --output json | from json
                    | where { (($in.body? | default "") | str contains "Claude finished") }
                    | get id | each { into int })
                if ($cs | is-empty) { null } else { $cs | math max }
            } catch { null })
            { pr: $pr, rid: $rid }
        } | where { $in.rid != null })

        let best_id = (if ($reviews | is-empty) { 0 } else { $reviews.rid | math max })
        let best_pr = (if ($reviews | is-empty) { "" } else { ($reviews | where rid == $best_id | get pr | first | into string) })

        # First ever run (or deleted state): seed the marker to the current max WITHOUT
        # blocking, so we never fire on stale reviews and don't eclipse lower-id ones.
        if $marker == 0 and $last_checked == 0 {
            try { $"($best_id)\n($now)\n" | save --force $state_file }
            exit 0
        }

        # Advance the marker (if there's a new review) and stamp the check time BEFORE deciding.
        let new_marker = (if $best_id > $marker { $best_id } else { $marker })
        try { $"($new_marker)\n($now)\n" | save --force $state_file } catch { exit 0 }  # persist failed -> no loop

        # Nothing new since the last acknowledgement -> allow the stop.
        if $best_id <= $marker { exit 0 }

        # New review -> ask Claude to keep going. Marker already advanced, so this fires
        # at most once for this comment id.
        let reason = $"A new review-agent review landed on PR #($best_pr) \(comment id ($best_id)\). Fetch it with `just review show ($best_pr)` and address any findings before stopping."
        print ({ decision: "block", reason: $reason } | to json --indent 0 | str replace --all "\n" "")
        exit 0
    } catch {
        exit 0   # fail-open: any unexpected error -> allow the stop
    }
}
