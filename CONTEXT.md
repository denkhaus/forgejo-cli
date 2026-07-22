# forgejo-cli

`forgejo-cli` is a Go CLI for Forgejo (`urfave/cli/v3`, generated mocks,
default-JSON LLM-friendly output, REST API only — no GraphQL). This glossary
captures terms specific to the project. The **Review agent** terms below are
expected to migrate to a dedicated agent-system repo — see ADR 0006; ADRs
carrying `tags: [review-agent]` travel with them.

## Language

### Review agent

**review-agent**:
The autonomous code-review agent that runs on every pull request, read-only,
posting one severity-grouped review comment. Lives in
`.forgejo/workflows/review-agent.yml`.
_Avoid_: auto-reviewer, bot

**on-demand-agent**:
The agent invoked by an `@claude` mention, assignee, or label (or `@claude` in
an issue body), responding to that specific request. Read-only.
_Avoid_: interactive agent, chat agent

**scope**:
An agent operating mode — `review` (proactive, every PR) or `on-demand`
(responsive to `@claude`). Each scope has its own workflow and prompt file(s).
_Avoid_: mode, trigger

**prompt-file**:
A markdown file under `.forgejo/prompts/<scope>/` that supplies the agent's
instructions via the action's `*_file` inputs (`custom_instructions_file`,
`direct_prompt_file`).
_Avoid_: prompt template, instruction file

**process-feedback**:
Meta-commentary on an agent's own prompt/config/process quality — distinct from
project-feedback (code findings) and telemetry (objective per-run metrics). The
content signal for the feedback loop.
_Avoid_: self-review, review feedback

**feedback-loop**:
The closed, human-gated cycle in which the review-agent's process feedback
drives optimization of its prompts/config — via the meta-agent (proposes) and
the prompt-reviewer-agent (reviews), each merge gated by a human. See ADR 0007.
_Avoid_: self-improvement, auto-tuning

**meta-agent**:
The write-capable agent that reads accumulated process feedback, distills
improvements, and opens a proposal issue + PR on `ci/review-agent-workflow`
(scoped to prompt/config files). Scheduled weekly + on-demand. See ADR 0007.
_Avoid_: optimizer agent, tuner

**prompt-reviewer-agent**:
The read-only agent that reviews config/prompt-change PRs (from the meta-agent)
with a dedicated prompt. Its own prompt is human-anchored, outside the loop —
the recursion boundary. See ADR 0007.
_Avoid_: prompt critic, second reviewer

**agent-feedback-issue**:
The rolling issue (label `agent-feedback`) that accumulates per-run process
feedback (reflection + telemetry) as comments — the store the meta-agent reads.
See ADR 0007.
_Avoid_: feedback log, telemetry issue
