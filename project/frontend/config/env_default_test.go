package config

import "testing"

func TestFromEnvDefault(t *testing.T) {
	t.Setenv("GO2JS_MODULE", "")
	cfg := FromEnv()
	if cfg.ModuleFormat != "commonjs" {
		t.Fatalf("%q", cfg.ModuleFormat)
	}
}
