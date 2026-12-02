package config

import "testing"

func TestDefault(t *testing.T) {
	c := Default()
	if c.ModuleFormat == "" {
		t.Fatalf("%#v", c)
	}
}
