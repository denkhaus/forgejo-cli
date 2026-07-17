// Package mocks contains generated mock implementations for testing.
package mocks

//go:generate go run go.uber.org/mock/mockgen -source=../shared/interface.go -destination=mock_forgejo_service.go -package=mocks github.com/denkhaus/forgejo-cli/internal/shared ForgejoService
//go:generate go run go.uber.org/mock/mockgen -source=../output/service.go -destination=mock_output_service.go -package=mocks github.com/denkhaus/forgejo-cli/internal/output OutputService
//go:generate go run go.uber.org/mock/mockgen -source=../auth/service.go -destination=mock_auth_service.go -package=mocks github.com/denkhaus/forgejo-cli/internal/auth AuthService
//go:generate go run go.uber.org/mock/mockgen -source=../config/service.go -destination=mock_config_service.go -package=mocks github.com/denkhaus/forgejo-cli/internal/config ConfigService
