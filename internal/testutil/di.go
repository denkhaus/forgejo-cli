package testutil

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/samber/do/v2"
)

// InjectorContext returns a context whose injector serves the given mock
// services, so command Actions run end-to-end through cmd.Run without
// touching the process-wide DI singleton (see di.WithInjector).
func InjectorContext(svc shared.ForgejoService, out output.OutputService) context.Context {
	inj := do.New()
	do.OverrideValue[shared.ForgejoService](inj, svc)
	do.OverrideValue[output.OutputService](inj, out)
	return di.WithInjector(context.Background(), inj)
}
