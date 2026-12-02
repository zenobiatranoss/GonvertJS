package config

import "testing"

func TestIsCommonJS(t *testing.T) {
	c := Config{ModuleFormat: "commonjs"}
	if !c.IsCommonJS() {
		t.Fatal("expected")
	}
}
