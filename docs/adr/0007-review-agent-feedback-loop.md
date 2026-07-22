---
tags: [review-agent]
---

# Review-agent feedback loop (meta-agent + prompt-reviewer-agent)

The review agent's prompts/config should improve over time from how it actually
runs — but there is no path for that today. Two dead ends emerged during design:

- **The run "summary" is not process feedback.** The Claude Code Report (posted
  as the PR comment + step summary) is the agent's *code-review output* plus
  *telemetry* (tokens, cost, duration). It contains no meta-commentary on the
  agent's own prompt/config quality. Parsing it for "process pain" yields noise.
- **Pure metrics are shallow for content.** Telemetry (token spikes, runaway
  duration, failures) catches *anomalies/misconfig* — it would have flagged the
  2.1.217 thinking-JSON flood — but cannot say *how* to improve a prompt's
  content. And free-form agent self-reflection is unreliable (confabulation).

Decision (2026-07-23): close the loop with a small, **human-gated, three-agent**
system, layered signals, and a hard recursion boundary. Builds on ADR 0006
(file-based prompts the meta-agent can edit) and ADR 0005 (the
`ci/review-agent-workflow` config branch the meta-agent targets).

## The loop

1. **Review-agent** (read-only, `review-agent.yml`, fires on *code* PRs) reviews
   code and emits a structured, **evidence-cited** `<process_feedback>` block
   (missing conventions, uncertain findings, prompt gaps); telemetry is in the
   `execution_file`.
2. **Post-run step** extracts reflection + telemetry and appends a comment to the
   rolling **`agent-feedback` issue** (matches the review-agent's comment-write
   token scope; no repo pollution; queryable; dogfoaded).
3. **Meta-agent** (`meta-agent.yml`, **scheduled weekly + on-demand**, **write-
   capable**) reads accumulated feedback, distills improvements, and opens a
   **proposal issue + PR** on `ci/review-agent-workflow` touching only
   prompt/config files. The meta-agent **verifies** each reflection claim against
   the prompt/code before proposing.
4. **Prompt-reviewer-agent** (`prompt-reviewer-agent.yml`, read-only, fires on
   *config/prompt* PRs) reviews the change with a dedicated prompt.
5. A human merges (or rejects). Loop closed.

## Routing

Path-filter, no double-reviews: the review-agent fires on PRs that change code
(`paths-ignore: .forgejo/prompts/**, .forgejo/workflows/**`); the
prompt-reviewer-agent fires on PRs that change config/prompt files (`paths:` the
same). Both run on `pull_request`; the filters split them.

## Signal layers

- **Telemetry** — objective trigger/screener (anomaly, runaway, failure).
- **Structured reflection** — the content signal; reliability is bought with
  structure + evidence-citation + meta-agent verification. Reflection is a
  *hypothesis source*, not truth.
- **Outcomes** — future backstop (human overrides, eval drift).

## Guardrails

- **Recursion boundary:** the meta-agent may optimize the review-agent's prompts
  but **not the prompt-reviewer's** — its prompt is human-anchored, outside the
  loop. This is where self-reference stops.
- **Blast radius:** the meta-agent pushes only to `ci/review-agent-workflow` and
  touches only prompt/config files (scoped token / path filter); never `main`,
  never arbitrary code.
- **Human gate** on every merge.

## Considered

- **Parse the run summary.** Rejected: it is project-review + telemetry, not
  process feedback.
- **Telemetry-only.** Rejected as primary: shallow for content optimization
  (kept as the trigger layer).
- **Free-form reflection.** Rejected: unreliable; replaced by structured +
  grounded + verified reflection.
- **Auto-apply changes.** Rejected: recursive self-modification risks silent
  degradation; the loop is propose-via-PR, human-merged.
- **Review-agent self-reviews its own prompt.** Rejected: conflict of interest;
  replaced by the separate prompt-reviewer-agent.
- **Eval/golden-set gate.** Deferred as a future regression backstop, not the
  primary signal (maintenance cost).

## Not yet decided (implementable details)

Reflection emission + stripping it from the PR comment (PR cleanliness); the
concrete prompts of all three agents; token scoping for the meta-agent; rotation
of the rolling `agent-feedback` issue.

## Revert

Collapse to a single review-agent with manual prompt tuning (no loop), or
re-introduce self-review of config PRs. Viable if the three-agent overhead isn't
justified by the improvements it produces.
