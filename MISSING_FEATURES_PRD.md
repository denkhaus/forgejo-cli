# Forgejo CLI - Missing Features Roadmap

## Executive Summary

This document outlines gaps and missing features discovered during real-world testing of the forgejo-cli executable. The features are prioritized by user impact and implementation complexity to guide the next development phases.

**Current Status**: Core issue, PR, and repository operations are functional, but significant gaps exist for complete repository lifecycle management and power user workflows.

**Testing Completed**: ✅ Built and tested forgejo-cli v0.1-dev on real Forgejo instance
**Test Repository**: denkhaus/forgejo-cli-test (created during testing)

---

## Priority Matrix

| Priority | Impact | Complexity | Count |
|----------|--------|------------|-------|
| 🔴 P0 | Critical | Low-Medium | 3 |
| 🟠 P1 | High | Medium | 4 |
| 🟡 P2 | Medium | High | 8 |
| 🟢 P3 | Low | Low-Medium | 5 |

---

## 🔴 P0: Critical Missing Features (Block Core Workflows)

### P0-1: Repository Deletion

**Problem**: Cannot delete test/repositories through CLI, forcing manual web UI cleanup.

**Impact**: Blocks automated testing workflows, leaves orphaned repos from CI/CD or scripts.

**Proposed Command**:
```bash
forgejo repo delete <owner/repo> [--force] [--no-confirmation]
```

**Acceptance Criteria**:
- Delete repository by owner/repo
- Require confirmation unless `--force` flag used
- Confirm deletion with user prompt
- Handle non-existent repos gracefully
- Support admin-only deletion if needed

**Implementation Notes**:
- Use Forgejo API: `DELETE /repos/{owner}/{repo}`
- Add to `commands/repo/delete.go`
- Requires write permissions

**Related Issues**: Testing workflow gap, CI/CD cleanup

---

### P0-2: Issue Dependency Management

**Problem**: Can view dependencies but cannot create relationships between issues, blocking dependency workflows.

**Impact**: Dependency management is read-only, making feature incomplete for planning workflows.

**Proposed Commands**:
```bash
forgejo issue deps add <issue-number> --depends-on <dep-number>
forgejo issue deps remove <issue-number> --dependency <dep-number>
forgejo issue deps clear <issue-number> [--all-dependencies]
```

**Acceptance Criteria**:
- Add dependency relationships between issues
- Remove specific or all dependencies
- Prevent circular dependencies
- Validate issue numbers exist
- Show success/error messages

**Implementation Notes**:
- Use Forgejo API: `POST/PUT /repos/{owner}/{repo}/issues/{index}/dependencies`
- Add to `commands/issue/deps.go` (extend existing)
- Dependency cycle detection required
- Consider batch operations: `--depends-on 1,2,3`

**Related Issues**: Issue planning, dependency tracking, workflow management

---

### P0-3: Repository Label Management

**Problem**: Cannot create/delete repository-level labels, only use pre-existing ones.

**Impact**: Limited to default labels ("bug", "enhancement"), cannot customize workflows.

**Proposed Commands**:
```bash
forgejo repo labels list <owner/repo>
forgejo repo labels create <owner/repo> --name <name> --color <color> --description <desc>
forgejo repo labels delete <owner/repo> <label-id-or-name>
forgejo repo labels update <owner/repo> <label-id-or-name> [--color <color>] [--description <desc>]
```

**Acceptance Criteria**:
- Create labels with name, color (hex), and description
- Delete labels by ID or name
- List all repository labels
- Update label properties
- Handle label conflicts gracefully

**Implementation Notes**:
- Use Forgejo API: `POST/GET/PUT/DELETE /repos/{owner}/{repo}/labels`
- Add to `commands/repo/labels.go`
- Color format: hex color codes (#FF0000)
- Support org-level labels vs repo-level labels

**Related Issues**: Custom workflows, team organization, issue categorization

---

## 🟠 P1: High Impact Improvements (User Experience)

### P1-1: Enhanced Error Messages with Suggestions

**Problem**: Generic error messages without helpful suggestions confuse users.

**Impact**: Poor developer experience, difficult debugging, higher support burden.

**Examples of Current Issues**:
```bash
# Current behavior
$ forgejo issue view --num 1
Incorrect Usage: flag provided but not defined: -num

# Desired behavior
$ forgejo issue view --num 1
Error: flag provided but not defined: -num
Did you mean? Use positional argument instead:
  forgejo issue view [options] <issue-number>
Example: forgejo issue view --repo owner/repo 123
```

**Proposed Improvements**:
- Suggest correct flag usage
- Show examples in error context
- Detect common mistakes (typos, wrong argument types)
- Provide "Did you mean?" suggestions for close matches
- Include command usage snippet in errors

**Acceptance Criteria**:
- All invalid flag errors show usage hints
- Flag typos suggest alternatives (Levenshtein distance)
- Missing required arguments show what's expected
- Include relevant examples in error output
- Consistent error format across commands

**Implementation Notes**:
- Create shared error handling in `shared/errors.go`
- Use string distance algorithms for suggestions
- Add usage snippets to command metadata
- Consider error codes for programmatic handling
- Add tests for error scenarios

**Related Issues**: DX, onboarding, support burden

---

### P1-2: Authentication Status Command

**Problem**: No visibility into current authentication state or configuration.

**Impact**: Users cannot verify login status, debug auth issues, or view current config.

**Proposed Command**:
```bash
forgejo status
forgejo config show
forgejo config test  # Test connection to Forgejo instance
```

**Acceptance Criteria**:
- Show current auth status (authenticated/unauthenticated)
- Display configured Forgejo URL
- Show current user/owner
- Display token status (if available)
- Test connectivity to Forgejo instance
- Show environment variables in use

**Implementation Notes**:
- Add to `commands/config/status.go`
- Read from env vars and stored credentials
- Use Forgejo API: `GET /user` to verify auth
- Show active configuration values
- Consider `--json` flag for programmatic output

**Related Issues**: Debugging, onboarding, auth troubleshooting

---

### P1-3: Repository Search Functionality

**Problem**: Only pagination-based listing, no search/filter capabilities.

**Impact**: Difficult to find specific repositories in large organizations.

**Proposed Command**:
```bash
forgejo repo search --query "cli" --owner "denkhaus" --language "Go"
forgejo repo search --archived --fork --mirror
```

**Acceptance Criteria**:
- Search by name, description
- Filter by language, owner, visibility
- Search archived repos
- Filter by repo type (fork, mirror, template)
- Support pagination for results
- Consistent output format with list command

**Implementation Notes**:
- Use Forgejo API: `GET /repos/search` with query params
- Add to `commands/repo/search.go`
- Reuse listing output formatting
- Add fuzzy search support if API supports it
- Consider regex search for advanced users

**Related Issues**: Repository discovery, large organizations, developer productivity

---

### P1-4: Enhanced Branch Operations

**Problem**: Limited branch management (create/delete only), missing common operations.

**Impact**: Cannot rename, protect, or merge branches through CLI.

**Proposed Commands**:
```bash
forgejo branch rename <old-name> <new-name> [--repo owner/repo]
forgejo branch protect <branch-name> [--repo owner/repo] [--pushers <users>] [--reviewers <users>]
forgejo branch unprotect <branch-name> [--repo owner/repo]
forgejo branch merge <source-branch> <target-branch> [--repo owner/repo] [--strategy <strategy>]
```

**Acceptance Criteria**:
- Rename branches with validation
- Protect branches with configurable rules
- Remove branch protection
- Merge branches with merge strategies (merge, rebase, squash)
- Handle merge conflicts gracefully
- Show merge status/preview

**Implementation Notes**:
- Use Forgejo API: `POST /repos/{owner}/{repo}/branches/{branch}/rename`
- Branch protection: `POST /repos/{owner}/{repo}/branches/{branch}/protection`
- Merge operations via PR creation and auto-merge or direct API
- Add to `commands/branch/rename.go`, `commands/branch/protect.go`, etc.
- Consider merge strategy validation

**Related Issues**: Branch management, CI/CD workflows, GitOps

---

## 🟡 P2: Medium Impact Features (Workflow Enhancements)

### P2-1: Issue Assignment Enhancement

**Problem**: Can assign issues but cannot list available users/teams for assignment.

**Impact**: Guesswork for assignee names, no autocomplete support.

**Proposed Commands**:
```bash
forgejo issue assignees list <owner/repo>
forgejo issue assign <issue-number> --assignee <username> [--repo owner/repo]
```

**Acceptance Criteria**:
- List available users with write access
- List teams available for assignment
- Validate assignee before assignment
- Support team assignments
- Show user/team details (role, permissions)

**Implementation Notes**:
- Use Forgejo API: `GET /repos/{owner}/{repo}/assignees`, `GET /orgs/{org}/teams`
- Add to `commands/issue/assignees.go`
- Extend existing `issue update` command
- Consider autocomplete integration for shell completion

**Related Issues**: Team collaboration, project management

---

### P2-2: Bulk Operations

**Problem**: Every operation targets single items, inefficient for batch workflows.

**Impact**: Time-consuming for bulk issue management, testing, cleanup.

**Proposed Commands**:
```bash
forgejo issue bulk close <owner/repo> --labels "bug,critical" --query "old issues"
forgejo issue bulk label <issue-numbers> --add "priority:high" --remove "priority:low"
forgejo repo bulk update <repos> --private --description "Updated description"
```

**Acceptance Criteria**:
- Bulk close multiple issues with filters
- Bulk label operations on multiple issues
- Bulk repository property updates
- Show affected items count before execution
- Support dry-run mode
- Rollback capability for safe bulk operations

**Implementation Notes**:
- Add to `commands/issue/bulk.go`, `commands/repo/bulk.go`
- Accept comma-separated lists or search queries
- Add `--dry-run` flag for preview
- Consider transaction support for atomicity
- Progress feedback for long operations

**Related Issues**: Bulk management, testing workflows, cleanup operations

---

### P2-3: Milestone Management

**Problem**: Cannot create/view milestones or associate issues with milestones.

**Impact**: No release planning or milestone tracking through CLI.

**Proposed Commands**:
```bash
forgejo milestone list <owner/repo> [--state open|closed|all]
forgejo milestone create <owner/repo> --title <title> --description <desc> --due-date <date>
forgejo milestone delete <owner/repo> <milestone-id-or-title>
forgejo milestone issues <owner/repo> <milestone-id-or-title>
forgejo issue milestone set <issue-number> --milestone <milestone-id> [--repo owner/repo]
```

**Acceptance Criteria**:
- Create milestones with title, description, due date
- List milestones with state filters
- Delete milestones
- Show issues in milestone
- Associate/disassociate issues with milestones
- Show milestone progress (open/closed issues count)

**Implementation Notes**:
- Use Forgejo API: `POST/GET/DELETE /repos/{owner}/{repo}/milestones`
- Add to `commands/milestone/` package
- Extend issue commands with milestone support
- Date format: ISO 8601 or human-readable
- Consider milestone search/filtering

**Related Issues**: Release planning, project management, sprint tracking

---

### P2-4: Interactive Mode

**Problem**: All commands require explicit flags, no wizards or prompts for complex operations.

**Impact**: Steep learning curve, less discoverable for new users.

**Proposed Feature**:
```bash
forgejo interactive  # Enter interactive mode
forgejo issue create --interactive  # Prompt for missing fields
```

**Acceptance Criteria**:
- Interactive prompts for complex multi-step operations
- Default values and suggestions
- History and navigation within interactive mode
- Auto-completion where applicable
- Exit to return to shell

**Implementation Notes**:
- Consider using `survey` or `promptui` libraries
- Add to `commands/interactive.go`
- Support command-specific interactive modes
- Remember user preferences if appropriate
- Graceful fallback to non-interactive mode

**Related Issues**: Onboarding, discoverability, user experience

---

### P2-5: Release Management

**Problem**: Repository supports releases but no CLI commands to manage them.

**Impact**: Cannot create releases, manage versioning through CLI.

**Proposed Commands**:
```bash
forgejo release list <owner/repo>
forgejo release create <owner/repo> --tag <tag> --name <name> --description <desc> --assets <files>
forgejo release delete <owner/repo> <tag-or-id>
forgejo release assets list <owner/repo> <tag>
forgejo release assets upload <owner/repo> <tag> --file <file> --name <name>
```

**Acceptance Criteria**:
- Create releases with tag, name, description
- List releases with details
- Delete releases
- Upload and manage release assets
- View release information
- Support draft releases and pre-release flags

**Implementation Notes**:
- Use Forgejo API: `POST/GET/DELETE /repos/{owner}/{repo}/releases`
- Add to `commands/release/` package
- File upload handling for assets
- Tag validation and creation
- Consider release notes from commits

**Related Issues**: Release management, versioning, CI/CD integration

---

### P2-6: Wiki Management

**Problem**: Repository supports wiki but no CLI commands to manage pages.

**Impact**: Cannot create/update wiki pages programmatically.

**Proposed Commands**:
```bash
forgejo wiki list <owner/repo>
forgejo wiki get <owner/repo> <page-name>
forgejo wiki create <owner/repo> <page-name> --content <content>
forgejo wiki update <owner/repo> <page-name> --content <content>
forgejo wiki delete <owner/repo> <page-name>
```

**Acceptance Criteria**:
- List wiki pages
- Get wiki page content
- Create/update wiki pages
- Delete wiki pages
- Support Markdown formatting
- Handle page naming conventions

**Implementation Notes**:
- Use Forgejo API: `GET/POST/PUT/DELETE /repos/{owner}/{repo}/wiki/*`
- Add to `commands/wiki/` package
- Consider Git-based wiki support (Forgejo uses Git)
- Handle page name encoding for URLs
- Support wiki attachments if applicable

**Related Issues**: Documentation management, knowledge base

---

### P2-7: Organization Support

**Problem**: Cannot list organizations or manage org-level resources.

**Impact**: Limited to personal repos, no team/org workflows.

**Proposed Commands**:
```bash
forgejo org list
forgejo org show <org-name>
forgejo org repos list <org-name>
forgejo org teams list <org-name>
forgejo org members list <org-name>
```

**Acceptance Criteria**:
- List organizations user belongs to
- Show organization details
- List org repositories
- List org teams and members
- Switch context between orgs
- Support org-level operations

**Implementation Notes**:
- Use Forgejo API: `GET /user/orgs`, `GET /orgs/{org}`
- Add to `commands/org/` package
- Consider org context in commands
- Permission handling for org operations
- Filter by org membership type

**Related Issues**: Team collaboration, organization management

---

### P2-8: Collaborator and Team Management

**Problem**: Cannot add/remove collaborators or manage team permissions through CLI.

**Impact**: Manual web UI management for access control.

**Proposed Commands**:
```bash
forgejo repo collaborators list <owner/repo>
forgejo repo collaborators add <owner/repo> <username> --permission <pull|push|admin>
forgejo repo collaborators remove <owner/repo> <username>
forgejo org teams add-repo <org-name> <team-name> <owner/repo> --permission <permission>
```

**Acceptance Criteria**:
- List repository collaborators
- Add/remove collaborators with permissions
- Manage team repository access
- Show current permissions
- Validate usernames and team names
- Permission level validation

**Implementation Notes**:
- Use Forgejo API: `GET/PUT/DELETE /repos/{owner}/{repo}/collaborators/{username}`
- Use Forgejo API: `PUT/DELETE /orgs/{org}/teams/{team}/repos/{owner}/{repo}`
- Add to `commands/repo/collaborators.go`, `commands/org/teams.go`
- Permission model: pull, push, admin
- Consider approval workflows for orgs

**Related Issues**: Access control, team management, security

---

## 🟢 P3: Low Impact (Quality of Life Improvements)

### P3-1: Shell Completion

**Problem**: No tab-completion support for commands, flags, and arguments.

**Impact**: Slower command entry, more typos, poorer developer experience.

**Proposed Feature**:
```bash
# Auto-generate completion scripts
forgejo completion bash > ~/.local/share/bash-completion/completions/forgejo
forgejo completion zsh > ~/.zsh/completion/_forgejo
forgejo completion fish > ~/.config/fish/completions/forgejo.fish
```

**Acceptance Criteria**:
- Generate completion scripts for bash, zsh, fish
- Complete commands and subcommands
- Complete flags with descriptions
- Complete repository names (cached or fetched)
- Complete usernames and team names
- Install completion for supported shells

**Implementation Notes**:
- Use `github.com/spf13/cobra` completion features
- Add to `cmd/forgejo/completion.go`
- Dynamic completion for repositories, users, labels
- Cache data for performance
- Document installation for each shell

**Related Issues**: DX, command efficiency

---

### P3-2: Examples in Help Text

**Problem**: Help text lacks usage examples, making features harder to discover.

**Impact**: Steeper learning curve, more trial-and-error needed.

**Proposed Improvement**:
```bash
$ forgejo issue create --help
NAME:
   forgejo issue create - Create a new issue

USAGE:
   forgejo issue create [options]

EXAMPLES:
   # Create a simple issue
   forgejo issue create --repo owner/repo --title "Bug found" --body "Description here"

   # Create issue with labels
   forgejo issue create --repo owner/repo --title "Feature request" --label "enhancement,high-priority"

   # Create issue with assignee
   forgejo issue create --repo owner/repo --title "Task" --assignee "username"
```

**Acceptance Criteria**:
- All commands have at least 2-3 usage examples
- Examples cover common use cases
- Examples show realistic data
- Examples demonstrate flags and options
- Consistent example format across commands

**Implementation Notes**:
- Add `Examples` field to cobra command definitions
- Consider separate `examples.go` files per command
- Validate examples in tests
- Keep examples up to date with API changes

**Related Issues**: Documentation, discoverability, onboarding

---

### P3-3: Enhanced Output Formatting

**Problem**: Limited table format, no colors, no export capabilities.

**Impact**: Harder to read and integrate with other tools.

**Proposed Features**:
```bash
forgejo issue list --output json | jq '.[] | select(.state == "open")'
forgejo issue list --output csv > issues.csv
forgejo issue list --output markdown
forgejo issue list --color auto  # auto, always, never
```

**Acceptance Criteria**:
- Support JSON, CSV, Markdown output formats
- Color support with auto/always/never modes
- Syntax highlighting for code blocks
- Exportable data for processing
- Configurable table columns

**Implementation Notes**:
- Extend existing output service in `internal/output/`
- Add CSV and Markdown formatters
- Use color libraries for terminal output
- Consider template-based formatting
- Environment variable for default format

**Related Issues**: Data export, integration, readability

---

### P3-4: Dry-Run Mode

**Problem**: Cannot preview operations without executing them.

**Impact**: Risky operations (deletions, bulk changes) lack safety checks.

**Proposed Feature**:
```bash
forgejo issue close --dry-run 123  # Preview close operation
forgejo repo delete --dry-run owner/repo  # Preview deletion
forgejo issue bulk close --dry-run --label "test"  # Preview bulk operation
```

**Acceptance Criteria**:
- Show what would be executed without making changes
- Display affected resources and their state
- Support for all write operations
- Clear indication of dry-run mode in output
- Consistent dry-run flag across commands

**Implementation Notes**:
- Add `--dry-run` flag to write operations
- Implement dry-run execution mode in service layer
- Show detailed diff/preview where applicable
- Log dry-run operations for audit trail
- Consider `--force` to skip dry-run prompts

**Related Issues**: Safety, testing, confidence in operations

---

### P3-5: Progress Indicators

**Problem**: No visual feedback for long-running operations.

**Impact**: Unclear if commands are still running, poor UX for slow operations.

**Proposed Feature**:
```bash
forgejo issue list --all  # Show progress for large result sets
forgejo repo create --name large-repo  # Show creation progress
```

**Acceptance Criteria**:
- Progress bars for long-running operations
- Spinner for indeterminate operations
- Item counters for batch operations
- Time estimates where possible
- Non-verbose mode to hide progress

**Implementation Notes**:
- Use progress libraries (e.g., `github.com/schollz/progressbar`)
- Add to command execution layer
- Respects `--quiet` and `--verbose` flags
- Handle terminal width and resize
- Consider async progress updates

**Related Issues**: UX, transparency, long-running operations

---

## Implementation Phases

### Phase 1: Foundation (Weeks 1-2)
- P0-1: Repository deletion
- P0-2: Issue dependency management
- P0-3: Repository label management
- P1-2: Authentication status command

**Goal**: Unblock core workflows and enable complete lifecycle management.

### Phase 2: User Experience (Weeks 3-4)
- P1-1: Enhanced error messages
- P1-3: Repository search
- P1-4: Enhanced branch operations
- P3-1: Shell completion

**Goal**: Improve developer experience and discoverability.

### Phase 3: Workflow Enhancement (Weeks 5-6)
- P2-1: Issue assignment enhancement
- P2-2: Bulk operations
- P2-3: Milestone management
- P2-4: Interactive mode (MVP)

**Goal**: Enable advanced workflows and team collaboration.

### Phase 4: Extended Features (Weeks 7-8)
- P2-5: Release management
- P2-6: Wiki management
- P2-7: Organization support
- P2-8: Collaborator management

**Goal**: Expand scope to full repository and organization management.

### Phase 5: Polish (Weeks 9-10)
- P3-2: Examples in help text
- P3-3: Enhanced output formatting
- P3-4: Dry-run mode
- P3-5: Progress indicators

**Goal**: Quality of life improvements and final polish.

---

## Technical Considerations

### API Compatibility
- All features must use Forgejo API (compatible with Gitea API)
- Test against multiple Forgejo versions
- Handle API deprecations gracefully

### Error Handling
- Consistent error format across all commands
- Human-readable error messages with technical details
- Error codes for programmatic handling

### Testing Strategy
- Unit tests for each new command
- Integration tests with test repository
- E2E tests for complete workflows
- Mock API responses for offline testing

### Documentation
- Update README with new commands
- Add examples to help text
- Create migration guides for new features
- Document breaking changes

### Performance
- Cache repository/user lists where appropriate
- Paginated responses for large result sets
- Progress feedback for long operations
- Concurrent API calls where safe

### Security
- Secure credential storage
- Token validation before operations
- Permission checks for destructive operations
- Audit logging for sensitive operations

---

## Success Metrics

### User Adoption
- Number of commands used per session
- Reduction in web UI usage for common tasks
- User satisfaction surveys

### Feature Usage
- Most used commands and features
- Error rates and user correction patterns
- Command completion usage

### Developer Experience
- Time to complete common workflows
- Error resolution time
- Learning curve for new users

### Code Quality
- Test coverage percentage
- Code review feedback
- Bug reports and feature requests

---

## Notes from Testing

**Test Environment**:
- Forgejo instance: https://git.cluster.mirtuell.net
- Test repository: denkhaus/forgejo-cli-test (created during testing)
- Test issues: 2 created (1 open, 1 closed with comment)
- Test branches: Listed 5 branches in forgejo-cli repo
- Tested commands: issue, pr, repo, branch, label, deps

**Test Results**:
- ✅ Build successful: `just build` produced working executable
- ✅ Authentication working via environment variables (direnv)
- ✅ Core functionality stable
- ❌ Cleanup required: Test repository must be manually deleted via web UI
- ❌ Label management limited to pre-existing labels
- ❌ No dependency creation capability

**User Feedback Opportunities**:
- Error message improvements needed (tested with wrong flag format)
- Config visibility would help with troubleshooting
- Repository search would improve navigation
- Shell completion would speed up workflow

---

## Appendix: Command Tree (Current vs. Planned)

### Current Commands
```
forgejo
├── login
├── logout
├── issue
│   ├── list
│   ├── view
│   ├── create
│   ├── update
│   ├── close
│   ├── reopen
│   ├── comment
│   ├── label
│   ├── deps (view only)
│   └── ready
├── pr
│   ├── list
│   ├── view
│   ├── create
│   ├── merge
│   ├── close
│   ├── comment
│   └── label
├── repo
│   ├── list
│   ├── view
│   └── create
├── branch
│   ├── list
│   ├── create
│   └── delete
└── version
```

### Planned Commands (Extended)
```
forgejo
├── login
├── logout
├── status (NEW)
├── config (NEW)
│   ├── show
│   └── test
├── issue
│   ├── list
│   ├── view
│   ├── create (with --interactive)
│   ├── update
│   ├── close
│   ├── reopen
│   ├── comment
│   ├── label
│   ├── deps
│   │   ├── view
│   │   ├── add (NEW)
│   │   └── remove (NEW)
│   ├── ready
│   ├── assignees (NEW)
│   │   ├── list
│   │   └── add
│   ├── milestone (NEW)
│   │   ├── set
│   │   └── clear
│   └── bulk (NEW)
│       └── close
├── pr
│   ├── list
│   ├── view
│   ├── create
│   ├── merge
│   ├── close
│   ├── comment
│   ├── label
│   └── milestones (NEW)
├── repo
│   ├── list
│   ├── search (NEW)
│   ├── view
│   ├── create
│   ├── delete (NEW)
│   ├── labels (NEW)
│   │   ├── list
│   │   ├── create
│   │   ├── update
│   │   └── delete
│   ├── collaborators (NEW)
│   │   ├── list
│   │   ├── add
│   │   └── remove
│   └── bulk (NEW)
│       └── update
├── branch
│   ├── list
│   ├── create
│   ├── delete
│   ├── rename (NEW)
│   ├── protect (NEW)
│   ├── unprotect (NEW)
│   └── merge (NEW)
├── milestone (NEW)
│   ├── list
│   ├── create
│   ├── view
│   ├── update
│   ├── delete
│   └── issues
├── release (NEW)
│   ├── list
│   ├── create
│   ├── view
│   ├── update
│   ├── delete
│   └── assets
│       ├── list
│       └── upload
├── wiki (NEW)
│   ├── list
│   ├── get
│   ├── create
│   ├── update
│   └── delete
├── org (NEW)
│   ├── list
│   ├── show
│   ├── repos
│   │   └── list
│   ├── teams
│   │   └── list
│   └── members
│       └── list
├── completion (NEW)
│   ├── bash
│   ├── zsh
│   ├── fish
│   └── install
├── interactive (NEW)
└── version
```

---

**Document Version**: 1.0
**Last Updated**: 2026-05-20
**Tested By**: forgejo-cli v0.1-dev
**Status**: Ready for prioritization and implementation planning