package config

import "os"

// FromEnv reads simple config from environment variables.
func FromEnv() Config {
	cfg := Default()
	if v := os.Getenv("GO2JS_MODULE"); v != "" {
		cfg.ModuleFormat = v
	}
	return cfg
}
