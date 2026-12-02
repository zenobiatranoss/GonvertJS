package config

import "testing"

func TestDefaultModule(t *testing.T) {
	if Default().ModuleFormat != "commonjs" {
		t.Fatal("bad default")
	}
}
