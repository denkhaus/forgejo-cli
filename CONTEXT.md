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
