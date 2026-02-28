# forgejo-cli Design Document

**Module Name:** `github.com/denkhaus/forgejo-cli`

**Created:** 2026-02-28

**Purpose:** A command-line application for Forgejo that replaces the Forgejo MCP Server for LLM applications. Token-efficient, smart CLI that LLMs can use without needing the MCP server.

---

## Key Design Decisions

### 1. SDK
- Use forgejo-sdk from `../forgejo-sdk` on branch `denkhaus-next`

### 2. Scope
- **Core Focus:** Issues, PRs, Repos (NOT full MCP parity)
- **Skip for now:** Actions, Variables, Runners, Wiki, Search

### 3. CLI Framework
- urfave/cli/v3

### 4. Command Structure (gh-like syntax)
```
forgejo issue list --state open --limit 10
forgejo issue view 123 --json
forgejo pr create --title "Fix" --base main
forgejo repo view owner/repo
```

### 5. Smart Features (ALL selected)
- **Label Resolution:** Resolve labels by name OR ID (like MCP already does)
- **Dependency Tracking:** Show blocked issues, track dependencies
- **Combined API Calls:** Issue + dependencies + comments in one call
- **Minimal Output:** Only relevant fields, not full API responses

### 6. JSON Mode
- Global `--json` flag for all commands

### 7. Hint Service
- Comprehensive hints for wrong inputs, missing args, API errors
- Can be disabled with `--no-hints`

---

## Project Structure

```
forgejo-cli/
├── cmd/                    # CLI commands (urfave/cli/v3)
│   ├── root.go            # Root command
│   ├── issue/             # Issue commands
│   ├── pr/                # PR commands
│   ├── repo/              # Repo commands
│   └── version.go
├── internal/
│   ├── di/                # DI Container (samber/do/v2)
│   ├── config/            # Config Service
│   ├── forgejo/           # Forgejo Client Wrapper
│   ├── output/            # Output Formatter (JSON/Text)
│   └── hint/              # Hint Service
├── pkg/
│   └── label/             # Label Resolver (Name→ID)
├── go.mod
└── go.sum
```

---

## Services (via DI)

### DI Container

```go
// internal/di/container.go
package di

import (
    "context"
    "sync"

    "github.com/denkhaus/forgejo-cli/internal/config"
    "github.com/denkhaus/forgejo-cli/internal/forgejo"
    "github.com/denkhaus/forgejo-cli/internal/hint"
    "github.com/denkhaus/forgejo-cli/internal/output"
    "github.com/samber/do/v2"
)

var (
    once     sync.Once
    instance do.Injector
)

type Container interface {
    GetInjector() do.Injector
    RegisterServices(ctx context.Context) do.Injector
    Shutdown()
}

type containerImpl struct {
    injector do.Injector
}

var _ Container = (*containerImpl)(nil)

func NewContainer() Container {
    return &containerImpl{
        injector: do.New(),
    }
}

func (p *containerImpl) GetInjector() do.Injector {
    return p.injector
}

func (p *containerImpl) RegisterServices(ctx context.Context) do.Injector {
    do.Provide(p.injector, config.ProvideService)
    do.Provide(p.injector, forgejo.ProvideService)
    do.Provide(p.injector, output.ProvideService)
    do.Provide(p.injector, hint.ProvideService)
    return p.injector
}

func (p *containerImpl) Shutdown() {
    _ = do.Shutdown[any](p.injector)
}

func GetOrCreateInjector() do.Injector {
    once.Do(func() {
        container := NewContainer()
        ctx := context.Background()
        instance = container.RegisterServices(ctx)
    })
    return instance
}

func MustInvoke[T any]() T {
    return do.MustInvoke[T](GetOrCreateInjector())
}
```

---

### ConfigService

**Environment Variables:**
- `FORGEJO_URL` - Forgejo server URL
- `FORGEJO_TOKEN` - API token
- `OUTPUT_FORMAT` - Default output format (text/json)
- `OUTPUT_NO_HINTS` - Disable hints by default

```go
// internal/config/service.go
package config

import (
    "github.com/kelseyhightower/envconfig"
    "github.com/samber/do/v2"
)

type forgejoConfig struct {
    URL   string `envconfig:"URL"`
    Token string `envconfig:"TOKEN"`
}

type outputConfig struct {
    Format  string `envconfig:"FORMAT"`
    NoHints bool   `envconfig:"NO_HINTS"`
}

type ConfigService interface {
    GetForgejoURL() string
    GetForgejoToken() string
    GetOutputFormat() string
    IsHintsEnabled() bool
}

type configImpl struct {
    Forgejo forgejoConfig `envconfig:"FORGEJO"`
    Output  outputConfig  `envconfig:"OUTPUT"`
}

var _ ConfigService = (*configImpl)(nil)

func ProvideService(injector do.Injector) (ConfigService, error) {
    cfg := &configImpl{}
    if err := envconfig.Process("", cfg); err != nil {
        return nil, err
    }
    return cfg, nil
}

func (p *configImpl) GetForgejoURL() string   { return p.Forgejo.URL }
func (p *configImpl) GetForgejoToken() string { return p.Forgejo.Token }
func (p *configImpl) GetOutputFormat() string {
    if p.Output.Format == "" {
        return "text"
    }
    return p.Output.Format
}
func (p *configImpl) IsHintsEnabled() bool { return !p.Output.NoHints }
```

---

### ForgejoService

```go
// internal/forgejo/service.go
package forgejo

import (
    forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo"
    "github.com/denkhaus/forgejo-cli/internal/config"
    "github.com/samber/do/v2"
)

type ForgejoService interface {
    Client() *forgejo_sdk.Client
    ListIssues(owner, repo string, opts forgejo_sdk.ListIssueOption) ([]*forgejo_sdk.Issue, error)
    GetIssue(owner, repo string, index int64) (*forgejo_sdk.Issue, error)
    // ... more methods
}

type forgejoImpl struct {
    client *forgejo_sdk.Client
}

var _ ForgejoService = (*forgejoImpl)(nil)

func ProvideService(injector do.Injector) (ForgejoService, error) {
    cfg := do.MustInvoke[config.ConfigService](injector)

    client, err := forgejo_sdk.NewClient(
        cfg.GetForgejoURL(),
        forgejo_sdk.SetToken(cfg.GetForgejoToken()),
    )
    if err != nil {
        return nil, err
    }

    return &forgejoImpl{client: client}, nil
}

func (p *forgejoImpl) Client() *forgejo_sdk.Client {
    return p.client
}
```

---

### OutputService

```go
// internal/output/service.go
package output

import (
    "encoding/json"
    "fmt"
    "os"

    "github.com/denkhaus/forgejo-cli/internal/config"
    "github.com/samber/do/v2"
)

type OutputService interface {
    Print(data any) error
    PrintError(err error) error
    SetJSONMode(enabled bool)
}

type outputImpl struct {
    jsonMode bool
}

var _ OutputService = (*outputImpl)(nil)

func ProvideService(injector do.Injector) (OutputService, error) {
    cfg := do.MustInvoke[config.ConfigService](injector)
    return &outputImpl{
        jsonMode: cfg.GetOutputFormat() == "json",
    }, nil
}

func (p *outputImpl) SetJSONMode(enabled bool) {
    p.jsonMode = enabled
}

func (p *outputImpl) Print(data any) error {
    if p.jsonMode {
        encoder := json.NewEncoder(os.Stdout)
        encoder.SetIndent("", "  ")
        return encoder.Encode(data)
    }
    fmt.Println(data)
    return nil
}

func (p *outputImpl) PrintError(err error) error {
    fmt.Fprintf(os.Stderr, "Error: %v\n", err)
    return nil
}
```

---

### HintService

```go
// internal/hint/service.go
package hint

import (
    "fmt"
    "strings"

    "github.com/denkhaus/forgejo-cli/internal/config"
    "github.com/samber/do/v2"
)

type HintCategory string

const (
    HintCategoryInput      HintCategory = "input"
    HintCategoryNotFound   HintCategory = "not_found"
    HintCategoryPermission HintCategory = "permission"
    HintCategoryAPI        HintCategory = "api"
    HintCategoryConfig     HintCategory = "config"
)

type HintContext struct {
    Command   string
    Args      map[string]any
    Resource  string
    Available []string
}

type HintService interface {
    GetHint(err error, context HintContext) string
    SetEnabled(enabled bool)
}

type hintImpl struct {
    enabled bool
}

var _ HintService = (*hintImpl)(nil)

func ProvideService(injector do.Injector) (HintService, error) {
    cfg := do.MustInvoke[config.ConfigService](injector)
    return &hintImpl{enabled: cfg.IsHintsEnabled()}, nil
}

func (p *hintImpl) SetEnabled(enabled bool) {
    p.enabled = enabled
}

func (p *hintImpl) GetHint(err error, context HintContext) string {
    if !p.enabled {
        return ""
    }

    errMsg := err.Error()

    // Input validation hints
    if strings.Contains(errMsg, "invalid") || strings.Contains(errMsg, "required") {
        return p.getInputHint(context)
    }

    // Not found hints
    if strings.Contains(errMsg, "not found") || strings.Contains(errMsg, "404") {
        return p.getNotFoundHint(context)
    }

    // Config hints
    if strings.Contains(errMsg, "token") || strings.Contains(errMsg, "unauthorized") {
        return "No Forgejo token found. Set via: export FORGEJO_TOKEN=your-token"
    }

    return ""
}

func (p *hintImpl) getInputHint(context HintContext) string {
    switch context.Command {
    case "issue view":
        return "Issue index must be a number. Example: forgejo issue view 123"
    case "pr create":
        return "Missing required flags. Example: forgejo pr create --title 'Fix' --base main"
    default:
        return fmt.Sprintf("Check command syntax: forgejo %s --help", context.Command)
    }
}

func (p *hintImpl) getNotFoundHint(context HintContext) string {
    if len(context.Available) > 0 {
        return fmt.Sprintf("Available options: %s", strings.Join(context.Available, ", "))
    }
    return fmt.Sprintf("Resource not found in %s. Verify it exists.", context.Resource)
}
```

---

## Smart Operations

### Label Resolution

```go
// pkg/label/resolver.go
package label

import (
    "context"
    forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo"
)

type Resolver struct {
    client *forgejo_sdk.Client
}

// Resolve accepts either label name (string) or ID (int64)
func (r *Resolver) Resolve(ctx context.Context, owner, repo string, label string) (int64, error) {
    // Try parsing as ID first
    var id int64
    if _, err := fmt.Sscanf(label, "%d", &id); err == nil {
        return id, nil
    }

    // Search by name
    labels, _, err := r.client.ListRepoLabels(owner, repo, forgejo_sdk.ListLabelsOptions{})
    if err != nil {
        return 0, err
    }

    for _, l := range labels {
        if strings.EqualFold(l.Name, label) {
            return l.ID, nil
        }
    }

    return 0, fmt.Errorf("label '%s' not found", label)
}
```

### Combined Issue View

```go
// Single command that fetches issue + comments + dependencies
type IssueView struct {
    Issue       *forgejo_sdk.Issue
    Comments    []*forgejo_sdk.Comment
    BlockedBy   []int64  // Dependencies
    Blocking    []int64  // What this issue blocks
}

func (s *forgejoImpl) GetIssueFull(ctx context.Context, owner, repo string, index int64) (*IssueView, error) {
    // Parallel fetch for efficiency
    var (
        issue      *forgejo_sdk.Issue
        comments   []*forgejo_sdk.Comment
        blockedBy  []int64
        blocking   []int64
        err        error
    )

    // Fetch issue
    issue, _, err = s.client.GetIssue(owner, repo, index)
    if err != nil {
        return nil, err
    }

    // Fetch comments in parallel with dependencies
    // ... implementation

    return &IssueView{
        Issue:     issue,
        Comments:  comments,
        BlockedBy: blockedBy,
        Blocking:  blocking,
    }, nil
}
```

---

## Command Examples

### Issue Commands

```bash
# List issues
forgejo issue list --state open --limit 10 --label bug

# View issue with context
forgejo issue view 123

# View issue as JSON (for LLMs)
forgejo issue view 123 --json

# Create issue
forgejo issue create --title "Bug in X" --body "Description"

# Add labels (by name OR id)
forgejo issue label 123 --add bug,feature
```

### PR Commands

```bash
# List PRs
forgejo pr list --state open

# View PR
forgejo pr view 45

# Create PR
forgejo pr create --title "Fix bug" --base main --head feature-branch

# Merge PR
forgejo pr merge 45 --squash
```

### Repo Commands

```bash
# View repo info
forgejo repo view owner/repo

# List repos
forgejo repo list --limit 20
```

---

## Implementation Phases

### Phase 1: Foundation
- Project initialization
- DI container setup
- Config service
- Basic CLI structure

### Phase 2: Core Services
- Forgejo client wrapper
- Output service
- Hint service

### Phase 3: Issue Commands
- issue list
- issue view
- issue create
- issue update
- Label resolver

### Phase 4: PR Commands
- pr list
- pr view
- pr create
- pr merge

### Phase 5: Repo Commands
- repo view
- repo list

### Phase 6: Smart Features
- Dependency tracking
- Combined API calls
- Minimal output formatting

---

## References

- SDK: `../forgejo-sdk` (branch: denkhaus-next)
- MCP Reference: `../forgejo-mcp`
- Guidance Files: `/home/denkhaus/dev/kb/guides/guide.golang.*.md`
