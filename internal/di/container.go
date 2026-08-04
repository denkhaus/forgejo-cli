// Package di provides dependency injection container for the forgejo-cli application.
package di

import (
	"context"
	"sync"

	"github.com/denkhaus/forgejo-cli/internal/auth"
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

// Container interface for DI operations
type Container interface {
	GetInjector() do.Injector
	RegisterServices(ctx context.Context) do.Injector
	Shutdown()
}

// containerImpl implements Container
// IMPORTANT: Implementation MUST be private (*Impl suffix)
type containerImpl struct {
	injector do.Injector
}

// Ensure containerImpl implements Container at compile time
var _ Container = (*containerImpl)(nil)

// NewContainer creates a new dependency injection container
func NewContainer() Container {
	return &containerImpl{
		injector: do.New(),
	}
}

// GetInjector returns the underlying injector
func (p *containerImpl) GetInjector() do.Injector {
	return p.injector
}

// RegisterServices registers all services in the dependency injection container
func (p *containerImpl) RegisterServices(_ context.Context) do.Injector {
	// Register config service first (other services depend on it)
	do.Provide(p.injector, config.ProvideService)

	// Register auth service (depends on config)
	do.Provide(p.injector, auth.ProvideService)

	// Register core services
	do.Provide(p.injector, forgejo.ProvideService)
	do.Provide(p.injector, output.ProvideService)
	do.Provide(p.injector, hint.ProvideService)

	return p.injector
}

// Shutdown gracefully shuts down the container
func (p *containerImpl) Shutdown() {
	_ = do.Shutdown[any](p.injector)
}

type injectorCtxKey struct{}

// WithInjector returns a copy of ctx carrying the given injector, which
// GetOrCreateInjector then returns in preference to the process-wide
// singleton. It is a test-only escape hatch that lets action-level tests run
// against a fresh, mock-backed injector without mutating the singleton;
// production code never sets it.
func WithInjector(ctx context.Context, inj do.Injector) context.Context {
	return context.WithValue(ctx, injectorCtxKey{}, inj)
}

// GetOrCreateInjector returns the DI injector for ctx: a test injector set via
// WithInjector if present, otherwise the lazily-built process-wide singleton.
func GetOrCreateInjector(ctx context.Context) do.Injector {
	if inj, ok := ctx.Value(injectorCtxKey{}).(do.Injector); ok {
		return inj
	}
	once.Do(func() {
		container := NewContainer()
		instance = container.RegisterServices(ctx)
	})
	return instance
}

// MustInvoke is a convenience wrapper that invokes a service from the singleton DI container.
//
// Usage:
//
//	cfg := di.MustInvoke[config.ConfigService](context.Background())
func MustInvoke[T any](ctx context.Context) T {
	return do.MustInvoke[T](GetOrCreateInjector(ctx))
}
