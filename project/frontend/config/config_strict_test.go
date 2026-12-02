package config

import "testing"

func TestConfigStrict(t *testing.T) {
	c := Config{Strict: true}
	if !c.Strict {
		t.Fatalf("%#v", c)
	}
}
