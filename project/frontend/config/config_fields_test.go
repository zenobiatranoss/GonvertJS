package config

import "testing"

func TestConfigFields(t *testing.T) {
	c := Config{ModuleFormat: "esm", SourceMap: true, Strict: false}
	if !c.SourceMap {
		t.Fatalf("%#v", c)
	}
}
