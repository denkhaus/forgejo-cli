package di

import (
	"context"
	"os"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/samber/do/v2"
)

func TestNewContainer(t *testing.T) {
	container := NewContainer()
	if container == nil {
		t.Fatal("NewContainer() returned nil")
	}

	injector := container.GetInjector()
	if injector == nil {
		t.Error("GetInjector() returned nil")
	}
}

func TestContainerRegisterServices(t *testing.T) {
	t.Setenv("FORGEJO_URL", "https://test.example.com")
	t.Setenv("FORGEJO_TOKEN", "test-token")

	container := NewContainer()
	ctx := context.Background()

	injector := container.RegisterServices(ctx)
	if injector == nil {
		t.Error("RegisterServices() returned nil")
	}

	// Verify config service can be invoked using do.MustInvoke
	cfg := do.MustInvoke[config.ConfigService](injector)
	if cfg == nil {
		t.Error("ConfigService not registered")
	}
}

func TestContainerShutdown(_ *testing.T) {
	_ = os.Setenv("FORGEJO_URL", "https://test.example.com")
	_ = os.Setenv("FORGEJO_TOKEN", "test-token")

	container := NewContainer()
	ctx := context.Background()
	_ = container.RegisterServices(ctx)

	// Shutdown should not panic
	container.Shutdown()
}

func TestGetOrCreateInjector(t *testing.T) {
	t.Setenv("FORGEJO_URL", "https://test.example.com")
	t.Setenv("FORGEJO_TOKEN", "test-token")

	ctx := context.Background()

	// First call should create the injector
	injector1 := GetOrCreateInjector(ctx)
	if injector1 == nil {
		t.Error("GetOrCreateInjector() returned nil")
	}

	// Second call should return the same instance
	injector2 := GetOrCreateInjector(ctx)
	if injector2 != injector1 {
		t.Error("GetOrCreateInjector() should return the same instance")
	}
}

func TestMustInvokeConfigService(t *testing.T) {
	t.Setenv("FORGEJO_URL", "https://test.example.com")
	t.Setenv("FORGEJO_TOKEN", "test-token")

	ctx := context.Background()

	// Test MustInvoke for config service
	cfg := MustInvoke[config.ConfigService](ctx)
	if cfg == nil {
		t.Error("MustInvoke[ConfigService]() returned nil")
	}
}
