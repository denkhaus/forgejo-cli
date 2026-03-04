# forgejo-cli LLM-Optimized Design

**Date:** 2026-03-03
**Status:** Approved
**Goal:** Transform forgejo-cli into a high-efficiency API aggregator optimized for LLM agent consumption

## Core Philosophy

**Guiding Principle:** forgejo-cli becomes a **high-efficiency API aggregator** - unopinionated about workflows, but optimized for LLM agent consumption.

**Architecture:**
```
Current:  CLI → SDK → Forgejo API (1:1 mapping)
New:      CLI → Batched SDK calls → Forgejo API (N:1 mapping)
```

## Output Model

**Single output mode:** Semi-compact JSON (always)

```bash
# Default: Semi-compact JSON
forgejo issue list
# {"num":6,"state":"open","title":"...","labels":["ready-to-merge"]}

# Help: Standard urfave/cli text (unchanged)
forgejo issue list --help
# NAME:
#    forgejo issue list - List issues
#    ...
```

**Semi-compact key reference:**
| Key | Full Name | Description |
|-----|-----------|-------------|
| `num` | number | Issue/PR number |
| `state` | state | open/closed/merged |
| `title` | title | Title |
| `labels` | labels | Label names array |
| `deps` | dependencies | Dependencies object |
| `comments` | comments | Comments array |
| `files` | files | Changed files (PR) |
| `commits` | commits | Commits (PR) |
| `mergeable` | mergeable | Can be merged (PR) |
| `created` | created | Creation timestamp |
| `updated` | updated | Update timestamp |
| `assignee` | assignee | Assignee username |
| `milestone` | milestone | Milestone name |
| `body` | body | Description body |

## Batched Commands

### Issue Commands

**Issue overview - combined fetch:**
```bash
forgejo issue view 6 --with-deps --with-comments
# Output: {"num":6,"state":"open","title":"...","labels":[...],"deps":{"blockedBy":[1,2],"blocking":[]},"comments":[...]}
```

**List with dependency filter:**
```bash
forgejo issue list --state open --no-blockers
# Returns only issues with no open dependencies
```

**List with label filters:**
```bash
forgejo issue list --has-label "ready-to-implement" --missing-label "in-implement"
```

**Dependency view:**
```bash
forgejo issue deps 6 --deep
# {"num":6,"deps":{"blockedBy":[{"num":5,"state":"closed"},{"num":7,"state":"open"}],"blocking":[9,10]}}
```

### Label Commands

**Batch add + remove:**
```bash
forgejo issue label 6 --add "in-implement,strategic" --remove "ready-to-implement"
# CLI resolves names to IDs, executes both operations, returns final state
# Output: {"num":6,"labels":["in-implement","strategic"]}
```

**Atomic label transition:**
```bash
forgejo issue label 6 --from "ready-to-implement" --to "in-implement"
# Output: {"num":6,"labels":["in-implement"]}
```

**Multi-issue operation:**
```bash
forgejo issue label 6,7,8 --add "priority-high"
```

### PR Commands

**Complete PR view:**
```bash
forgejo pr view 12 --with-files --with-commits --with-comments
```

**Review summary - aggregated review state:**
```bash
forgejo pr view 12 --review-summary
# Output: {"num":12,"state":"open","reviewState":"approved","issues":0,"mergeable":true}
```

**List with filters:**
```bash
forgejo pr list --mergeable --has-label "ready-to-merge"
```

## Implementation Phases

### Phase 1: Output Refactor
- Remove `--json` flag from output service
- Make semi-compact JSON the default output
- Update all commands to use new output format
- Update output service to use semi-compact keys

**Files to modify:**
- `internal/output/output.go`
- `internal/output/minimal.go`
- All command files (remove `--json` flag handling)

### Phase 2: Issue Batching
- Add `--with-deps` and `--with-comments` flags to `issue view`
- Add `--no-blockers` filter to `issue list`
- Add `--has-label` and `--missing-label` filters to `issue list`
- Add `issue deps` command with `--deep` flag
- Extend `ForgejoService` interface with batched methods

**Files to modify:**
- `internal/shared/interface.go`
- `internal/forgejo/service.go`
- `commands/issue/view.go`
- `commands/issue/list.go`
- `commands/issue/deps.go` (new)

### Phase 3: Label Operations
- Add `--from` / `--to` flags for atomic transitions
- Add multi-issue support (comma-separated indices)
- Extend batch add/remove to handle both in single call
- Add same enhancements to PR label commands

**Files to modify:**
- `commands/issue/label.go`
- `commands/pr/label.go`
- `internal/forgejo/service.go` (add batch label method)

### Phase 4: PR Batching
- Add `--with-files`, `--with-commits`, `--with-comments` flags to `pr view`
- Add `--review-summary` flag to `pr view`
- Add `--mergeable` filter to `pr list`
- Add `--has-label`, `--missing-label` filters to `pr list`

**Files to modify:**
- `internal/shared/interface.go`
- `internal/forgejo/service.go`
- `commands/pr/view.go`
- `commands/pr/list.go`

## Design Decisions

1. **No `--human` flag** - Humans can use `jq` to format JSON output
2. **No `--json` flag** - JSON is the default and only output format
3. **Standard `--help`** - Keep urfave/cli text help unchanged
4. **Semi-compact keys** - Balance between token efficiency and clarity
5. **Unopinionated** - No hardcoded label names or workflow assumptions
6. **Flexible** - Commands adapt to different scenarios via flags

## Success Criteria

- Single CLI call replaces 3-5 MCP calls in common agent workflows
- Output token count reduced by ~50% compared to current JSON output
- All existing functionality preserved (backward compatible flags removed only)
- Label resolution handled internally (no name→ID lookup needed by caller)
