Review this pull request. Read the diff and the full changed files, then post
one consolidated review comment grouped by severity
(bugs > security > conventions > nits), citing file:line for every finding.
Then close with an **Action items** section: the findings as concrete, prioritized
tasks — 🔴 must-fix / 🟡 should-fix / 🟢 optional — each with a one-line ✅ success
criterion (a test, command, or observable, not a restatement). Omit it only if
there's nothing actionable.

End your review with a single machine-readable verdict line — it drives the
structured PR review the action posts (APPROVE / REQUEST_CHANGES / COMMENT).
The LAST line of your review MUST be exactly one of:

- `VERDICT: REQUEST_CHANGES` — at least one 🔴 must-fix item
- `VERDICT: APPROVE` — no 🔴 must-fix items (ship it; 🟡/🟢 are non-blocking)
- `VERDICT: COMMENT` — informational only, nothing to action

The review body above the verdict line must be non-empty.

Do not edit files or push — you are read-only.
