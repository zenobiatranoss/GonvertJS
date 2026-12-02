package config

import "testing"

func TestConfigModule(t *testing.T) {
	c := Config{ModuleFormat: "esm"}
	if c.ModuleFormat != "esm" {
		t.Fatalf("%#v", c)
	}
}
