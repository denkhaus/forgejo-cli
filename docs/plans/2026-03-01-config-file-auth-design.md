# Design: Config File Support and Login/Logout Commands

**Date:** 2026-03-01
**Status:** Draft
**Related Issues:** #1 (Phase 1 - Project Foundation)

## Overview

Add config file support to `forgejo-cli` for persisting authentication credentials, enabling a `login` command workflow instead of requiring environment variables for every invocation.

## Goals

1. Persist Forgejo URL and token in `~/.config/forgejo-cli/config.yaml`
2. Implement `forgejo login` and `forgejo logout` commands
3. Support dual-layer config: env vars override file values
4. Maintain backward compatibility with environment-only usage

## Non-Goals

- **Multiple profiles** - Single active configuration only
- **Default repo persistence** - Removed to avoid conflicts when multiple LLM agents use the CLI
- **Username/password auth** - Token-based only

---

## Config File Structure

**Location:** `~/.config/forgejo-cli/config.yaml`

```yaml
# Forgejo CLI configuration
url: https://git.example.com
token: your-api-token-here
```

**Priority Order (highest to lowest):**
1. Environment variables (`FORGEJO_URL`, `FORGEJO_TOKEN`)
2. Config file values
3. Hardcoded defaults (only for URL)

**File Permissions:**
- Config file created with `0600` permissions (owner read/write only)
- Directory created with `0700` permissions

---

## Service Interface (No Changes)

The public `ConfigService` interface remains unchanged:

```go
// ConfigService defines the interface for application configuration.
type ConfigService interface {
    // Forgejo configuration
    GetForgejoURL() string
    GetForgejoToken() string

    // Output configuration
    GetOutputFormat() string
    IsHintsEnabled() bool
}
```

---

## Internal Implementation

### New Private Structs

```go
// fileConfig holds config from YAML file
type fileConfig struct {
    URL   string `yaml:"url"`
    Token string `yaml:"token"`
}

// configImpl embeds both sources
type configImpl struct {
    file fileConfig    // Loaded from YAML
    env  envConfig     // Loaded from env vars (existing)
}
```

### Loading Logic

```go
func ProvideService(injector do.Injector) (ConfigService, error) {
    cfg := &configImpl{}

    // 1. Load file config (if exists)
    if err := cfg.loadFileConfig(); err != nil && !os.IsNotExist(err) {
        return nil, fmt.Errorf("loading config file: %w", err)
    }

    // 2. Load env config (overrides file)
    if err := envconfig.Process("", &cfg.env); err != nil {
        return nil, fmt.Errorf("processing env config: %w", err)
    }

    // 3. Validate: at least one source provides credentials
    if cfg.GetForgejoURL() == "" || cfg.GetForgejoToken() == "" {
        return nil, ErrNoConfig
    }

    return cfg, nil
}
```

### Getter Methods (Merge Logic)

```go
func (p *configImpl) GetForgejoURL() string {
    if p.env.URL != "" {
        return p.env.URL
    }
    return p.file.URL
}

func (p *configImpl) GetForgejoToken() string {
    if p.env.Token != "" {
        return p.env.Token
    }
    return p.file.Token
}
```

### File Path Resolution

```go
func getConfigPath() (string, error) {
    configDir, err := os.UserConfigDir()
    if err != nil {
        return "", fmt.Errorf("getting user config dir: %w", err)
    }
    return filepath.Join(configDir, "forgejo-cli", "config.yaml"), nil
}
```

---

## Login/Logout Commands

### Command: `forgejo login`

**Location:** `commands/login.go`

```
Usage: forgejo login --url <forgejo-url> --token <api-token>

Flags:
  --url, -u     Forgejo server URL (required)
  --token, -t   API token (required)
```

**Behavior:**
1. Validate URL is parseable
2. Validate credentials by calling Forgejo `GetMyUserInfo()` API
3. Create `~/.config/forgejo-cli/` directory with `0700` permissions
4. Write `config.yaml` with `0600` permissions
5. Print success message with authenticated username

**Example:**
```bash
$ forgejo login --url https://git.example.com --token abc123
Logged in as @username to https://git.example.com
```

### Command: `forgejo logout`

**Location:** `commands/logout.go`

```
Usage: forgejo logout

Flags:
  --purge, -p   Also remove config directory (default: false)
```

**Behavior:**
1. Delete `config.yaml` file
2. With `--purge`: remove entire `~/.config/forgejo-cli/` directory
3. Print confirmation

---

## Error Handling

### New Error Types

```go
var (
    // ErrNoConfig is returned when no configuration is available
    ErrNoConfig = errors.New("no configuration found: set FORGEJO_URL and FORGEJO_TOKEN or run 'forgejo login'")
)
```

### Error Messages

| Scenario | Message |
|----------|---------|
| No config file, no env vars | `no configuration found: set FORGEJO_URL and FORGEJO_TOKEN or run 'forgejo login'` |
| Invalid URL | `invalid URL: <url>` |
| Login failed (bad credentials) | `authentication failed: invalid token or URL` |
| Config file not readable | `error reading config file: <path>: <error>` |

---

## Testing Strategy

Following `guide.golang.testing.md` guidelines.

### Test File Locations

| File | Purpose |
|------|---------|
| `internal/config/service_test.go` | Config loading tests |
| `internal/config/login_test.go` | Login/logout command tests |
| `internal/mocks/generate.go` | Mock generation |

### Required Tests

| Test | Description |
|------|-------------|
| `TestEnvOverridesFile` | Env var takes precedence over file value |
| `TestFileOnlyConfig` | URL/Token from file when env not set |
| `TestEnvOnlyConfig` | URL/Token from env when file missing |
| `TestMissingBothSources` | Returns `ErrNoConfig` error |
| `TestMissingConfigFile` | No error when file doesn't exist (env used) |
| `TestLoginWritesConfig` | Login creates file with correct content |
| `TestLoginValidatesCredentials` | Login calls GetMyUserInfo to validate |
| `TestLogoutRemovesConfig` | Logout deletes config file |
| `TestLogoutPurgeRemovesDir` | Logout --purge removes directory |
| `TestConfigFilePermissions` | File created with 0600 permissions |

### Test Helpers

```go
// setupTestConfig creates a temp config dir with optional content
// Returns config path and cleanup function
func setupTestConfig(t *testing.T, content string) (path string, cleanup func())

// setTestEnv sets an env var and returns a cleanup function
func setTestEnv(t *testing.T, key, value string) (cleanup func())

// setupTestInjector creates a DI injector with mocked ForgejoService
func setupTestInjector(t *testing.T, mockForgejo *mocks.MockForgejoService) do.Injector
```

### Mock Generation

Following `guide.golang.testing.md` - use `go.uber.org/mock/gomock`:

```go
// internal/mocks/generate.go
package mocks

//go:generate go run go.uber.org/mock/mockgen -source=../config/service.go -destination=mock_config_service.go -package=mocks github.com/denkhaus/forgejo-cli/internal/config ConfigService
//go:generate go run go.uber.org/mock/mockgen -source=../forgejo/service.go -destination=mock_forgejo_service.go -package=mocks github.com/denkhaus/forgejo-cli/internal/forgejo ForgejoService
```

### DI Pattern for Tests

```go
func TestLoginValidatesCredentials(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockForgejo := mocks.NewMockForgejoService(ctrl)
    mockForgejo.EXPECT().
        GetMyUserInfo(gomock.Any()).
        Return(&models.User{Login: "testuser"}, nil)

    injector := do.New()
    do.ProvideValue[forgejo.ForgejoService](injector, mockForgejo)

    // Test login command with mocked service
    // ...
}
```

### Coverage Requirement

- Target: >= 80% coverage for `internal/config/` package
- Run: `go test ./internal/config -coverprofile=/tmp/config_coverage.out && go tool cover -func=/tmp/config_coverage.out | tail -20`

---

## File Structure

```
internal/
├── config/
│   ├── service.go        # ConfigService interface + implementation
│   ├── service_test.go   # Config loading tests
│   ├── file.go           # File config loading/saving (new)
│   ├── file_test.go      # File operations tests (new)
│   └── errors.go         # Error types (new)
├── mocks/
│   ├── generate.go       # Mock generation directives
│   ├── mock_config_service.go    # Generated
│   └── mock_forgejo_service.go   # Generated
commands/
├── login.go              # Login command (new)
├── login_test.go         # Login tests (new)
├── logout.go             # Logout command (new)
└── logout_test.go        # Logout tests (new)
```

---

## Dependencies

| Package | Purpose |
|---------|---------|
| `gopkg.in/yaml.v3` | YAML parsing for config file |
| `go.uber.org/mock/gomock` | Mock generation for tests |
| `github.com/samber/do/v2` | Dependency injection (existing) |
| `github.com/kelseyhightower/envconfig` | Environment config (existing) |

---

## Implementation Order

1. **Config file loading** - Add `file.go` with load/save functions
2. **Update service.go** - Merge file + env configs
3. **Add error types** - `ErrNoConfig` in `errors.go`
4. **Login command** - `commands/login.go`
5. **Logout command** - `commands/logout.go`
6. **Generate mocks** - Update `mocks/generate.go`
7. **Write tests** - All test files
8. **Update DI container** - Register new services if needed

---

## Verification Checklist

- [ ] `go build ./...` passes
- [ ] `go test ./...` passes with >= 80% coverage
- [ ] `golangci-lint run` passes
- [ ] Manual test: `forgejo login --url X --token Y` works
- [ ] Manual test: `forgejo logout` removes config
- [ ] Manual test: env vars override file config
- [ ] Config file has 0600 permissions
