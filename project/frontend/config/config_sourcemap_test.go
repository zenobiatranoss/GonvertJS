package config

import "testing"

func TestConfigSourceMap(t *testing.T) {
	c := Config{SourceMap: true}
	if !c.SourceMap {
		t.Fatalf("%#v", c)
	}
}
