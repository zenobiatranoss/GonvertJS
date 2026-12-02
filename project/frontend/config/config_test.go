package config

import "testing"

func TestDefaultAndValidate(t *testing.T) {
	cfg := Default()
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
	cfg.ModuleFormat = "esm"
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
	cfg.ModuleFormat = "bad"
	if err := Validate(cfg); err == nil {
		t.Fatal("expected error")
	}
}
