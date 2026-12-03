package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// FileConfig holds configuration for YAML file storage (exported for auth package).
type FileConfig struct {
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
}

// fileConfig holds configuration loaded from YAML file (internal).
type fileConfig struct {
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
}

// getConfigPath returns the path to the config file. A path override is supplied
// out-of-band via DI (see ResolveConfigPath): the bootstrap resolves the
// --config flag / FORGEJO_CONFIG env (urfave/cli ValueSources) and registers it
// before ConfigService is constructed. getConfigPath itself must not read the env
// directly — guide.golang.config.md forbids os.Getenv in production (#40/#95,
// ADR 0008).
func getConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("getting user config dir: %w", err)
	}
	return filepath.Join(configDir, "forgejo-cli", "config.yaml"), nil
}

// loadFileConfig loads configuration from the specified file path.
func loadFileConfig(path string) (*fileConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &fileConfig{}, nil
		}
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	// Decode through a yaml.Node so unquoted gopass directives (YAML custom
	// tags) survive parsing — see normalizeGopassTags.
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}
	normalizeGopassTags(&doc)

	var cfg fileConfig
	if err := doc.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	return &cfg, nil
}

// saveFileConfig saves configuration to the specified file path.
func saveFileConfig(path string, cfg *fileConfig) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("writing config file: %w", err)
	}

	return nil
}

// SaveFileConfig saves configuration to the specified file path (exported).
func SaveFileConfig(path string, cfg *FileConfig) error {
	return saveFileConfig(path, (*fileConfig)(cfg))
}

// DeleteFileConfig removes the config file.
func DeleteFileConfig(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("deleting config file: %w", err)
	}
	return nil
}

// DeleteConfigDir removes the entire config directory.
func DeleteConfigDir(path string) error {
	dir := filepath.Dir(path)
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("deleting config directory: %w", err)
	}
	return nil
}
