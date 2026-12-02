package config

import "testing"

func TestIsESM(t *testing.T) {
	c := Config{ModuleFormat: "esm"}
	if !c.IsESM() {
		t.Fatal("expected esm")
	}
}
