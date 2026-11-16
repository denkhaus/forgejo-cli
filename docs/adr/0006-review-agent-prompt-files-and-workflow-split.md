---
tags: [review-agent]
---

# Review-agent prompt files and workflow split

The review agent's prompts are inline in
`.forgejo/workflows/review-agent.yml`: a 4-line `direct_prompt` (the review task)
and a ~26-line `custom_instructions` block (persona + repo conventions), the
latter **duplicated verbatim across both jobs** (`auto-review` and `on-demand`).
We want to (a) deduplicate, (b) sharpen and edit prompts as prose without
touching workflow plumbing, and (c) make the workflow reusable across repos by
copy-distribution, where only the prompts differ per repo.

A second driver: the repo's `CLAUDE.md` is auto-loaded by Claude Code on every
run, but much of it is dev noise (lefthook install, integration-test docker,
agent-skills/domain docs) irrelevant to a CI review job — while the
review-relevant conventions are exactly what `custom_instructions` restates. We
want the prompt file to be the **sole, curated** source and the dev `CLAUDE.md`
out of the CI agent's context.

Decision (2026-07-22):

- **Prompts as files.** Agent instructions live under
  `.forgejo/prompts/<scope>/`: `instructions.md` per scope (persona +
  conventions + posture) and `review/direct-prompt.md` (the review task). The
  forgejo-claude-code-action **fork** (`denkhaus/forgejo-claude-code-action`)
  gains three inputs to consume them: `custom_instructions_file`,
  `direct_prompt_file` (path → read in `create-prompt.ts`), and
  `suppress_claude_md` (bool, default false → the fork removes `CLAUDE.md` and
  `.claude/CLAUDE.md` before Claude Code runs). Every prompt-bearing input has a
  `*_file` variant, so all prompt content is steerable via files. The fork's own
  ADR records the input design.
- **Persona in-prompt; CLAUDE.md suppressed — not swapped.** The curated persona
  rides in `custom_instructions_file` (in-prompt, highest attention);
  `suppress_claude_md: true` removes the dev `CLAUDE.md`. We do **not** swap a
  fake `CLAUDE.md` into place — suppression + in-prompt delivery is cleaner and
  keeps the persona in the higher-attention slot.
- **Two workflows, per-scope.** Split the single file into
  `review-agent.yml` (`on: pull_request`; `direct_prompt_file` +
  `custom_instructions_file` + `suppress_claude_md`) and `on-demand-agent.yml`
  (`on: issue_comment`/`issues`; `custom_instructions_file` only — the `@claude`
  body is the task — + `suppress_claude_md`). Prompt files are **per-scope and
  self-contained** (divergence-friendly), accepting deliberate cross-file
  similarity over a shared file; each carries a `keep-in-sync` note to curb drift.
- **Both scopes read-only** (`read,grep,ls`); tooling stays a per-repo decision.
- **Reuse = copy-distribution.** The workflows are repo-agnostic; the prompt
  files are the only per-repo variable. No shared callable, no public repo.
- **Sequencing.** The fork inputs land and are tagged first; only then does
  forgejo-cli split the live workflow and point it at the new fork ref. The
  live `review-agent.yml` is **not** touched until the fork is tagged, or the
  live agent breaks.

This work continues on the `ci/review-agent-workflow` branch (ADR 0005).

## Considered

- **Shared conventions file (DRY).** Point both jobs' `custom_instructions_file`
  at one `conventions.md`, scope difference only in `direct_prompt_file` /
  `@claude` body. Rejected: the scopes are expected to diverge; per-scope files
  buy divergence room at the cost of deliberate similarity.
- **CLAUDE.md swap (workflow-level `rm` + `cp`).** Replace `CLAUDE.md` with a
  curated version after checkout, pre-fork. Superseded: owning the fork lets us
  suppress `CLAUDE.md` and deliver the persona in-prompt cleanly — no workflow
  hack, higher-attention slot.
- **Native fork file-inputs vs. swap.** Chose the fork (we own it as a
  playground); the swap was only ever a bridge for the un-forked action.
- **Cross-repo reusable workflow (`workflow_call`).** Rejected in favor of
  copy-distribution: avoids the public-shared-repo constraint and keeps each
  consumer's workflow owned and self-contained; prompts remain the only
  per-repo variable.
- **PR-review output (formal reviews vs. issue comments).** Separate effort with
  its own ADR; this ADR covers prompt externalization only.

## Extraction tagging

ADRs carrying `tags: [review-agent]` frontmatter belong to the review-agent /
agent system and are candidates for extraction when agent-system development
moves to its own repo (currently 0005 and 0006). The agent's further development
is expected to outgrow forgejo-cli; the tag marks what travels.

## Revert

Collapse back to a single workflow with inline `custom_instructions` /
`direct_prompt` (no fork dependency), or consolidate the per-scope prompt files
into a shared `conventions.md`. Viable if per-scope divergence proves
unnecessary or the fork ceases to be maintained.

## Addendum (2026-11): agent memory moved CLAUDE.md → AGENTS.md

The repo's dev agent memory is now `AGENTS.md` (cross-agent standard); the root
`CLAUDE.md` was removed, the `.claude/CLAUDE.md` overlay stays. The suppression
mechanics extend to it: forgejo-claude-code-action v1.1.4 adds `suppress_agents_md`
(input + conditional rm step, mirroring `suppress_claude_md`), both agent
workflows set it, and each additionally runs a local "Suppress AGENTS.md" step as
belt-and-suspenders. The posture is unchanged: persona in-prompt, agent memory
suppressed, prompt file as the sole curated steering source. (Tracked in #152;
bundled claude-code is still pinned to 1.0.62, which predates AGENTS.md auto-load.)
