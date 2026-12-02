package config

import "testing"

func TestHasSourceMap(t *testing.T) {
	c := Config{SourceMap: true}
	if !c.HasSourceMap() {
		t.Fatal("expected")
	}
}
