package config

import "fmt"

// Validate checks configuration values.
func Validate(cfg Config) error {
	switch cfg.ModuleFormat {
	case "commonjs", "esm":
		return nil
	case "":
		return fmt.Errorf("module format is required")
	default:
		return fmt.Errorf("unsupported module format: %s", cfg.ModuleFormat)
	}
}
