package config

import "testing"

func TestFromEnv(t *testing.T) {
	t.Setenv("GO2JS_MODULE", "esm")
	cfg := FromEnv()
	if cfg.ModuleFormat != "esm" {
		t.Fatalf("got %q", cfg.ModuleFormat)
	}
}
