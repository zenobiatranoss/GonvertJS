package config

import "testing"

func TestHasModuleFormat(t *testing.T) {
	c := Config{ModuleFormat: "esm"}
	if !c.HasModuleFormat() {
		t.Fatal("expected")
	}
}
