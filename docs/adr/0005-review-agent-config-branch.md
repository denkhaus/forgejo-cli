---
tags: [review-agent]
---

# Review-agent configuration branch (`ci/review-agent-workflow`)

`forgejo-cli` ships a review-only code agent in
`.forgejo/workflows/review-agent.yml` (added in PR #79), and we expect to keep
tuning it — triggers, `allowed_tools`, `custom_instructions`, timeouts — and
later (via a fork of `yellowback/forgejo-claude-code-action`) switch its output
from issue comments to formal PR reviews. That means frequent, small edits to
essentially one workflow file plus related docs. We want a single, known branch
to return to for that work, rather than inventing a throwaway branch name each
time.

The hard constraint: Forgejo Actions runs the workflow that governs **live**
PRs/issues from the **default branch (`main`)**. A workflow file that lives only
on a feature branch does not control the live agent (the only exception is the
agent self-reviewing the branch's own PR, which uses that branch's workflow). So
a permanently divergent "config branch" would mean edits never take effect, and
`main` must remain the source of truth.

Decision (2026-07-21): keep `ci/review-agent-workflow` as the dedicated,
recurring workspace branch for review-agent configuration and related docs.
Before each bout of work, bring it up to date with `main` (rebase or reset to
`main`); make the edit; let the agent self-review the resulting PR; merge to
`main` promptly so the live workflow stays in sync. The branch is a workspace,
not a divergent line of development — `main` is the source of truth, and the
agent reviewing its own config PR is a useful feedback loop.

## Considered

- **Ad-hoc throwaway branch per tweak (e.g. `ci/review-agent-<topic>`)** —
  rejected: loses the "one known place to checkout for agent work" convenience;
  branch names drift and context is scattered.
- **Commit review-agent config straight to `main`** — rejected: bypasses the
  agent's self-review and CI, and the repo's PR-first convention.
- **A permanently divergent long-lived branch** — rejected: the workflow on the
  branch would not run for live PRs (Forgejo uses `main`'s workflow), and the
  branch would drift from `main` into merge-conflict territory.
- **Recurring workspace branch, kept current with `main` (chosen)** — one known
  branch to checkout; edits reach `main` via short-lived PRs that the agent
  reviews; `main` stays the source of truth. Trade-off: requires the
  rebase/reset + merge discipline above (normal git hygiene).

## Revert

Switch to per-change throwaway branches, or allow review-agent config edits
directly on `main`. Either is viable if the "single known branch" convenience
stops justifying the discipline. If the agent is ever removed, delete the branch
and this ADR's subject along with it.
