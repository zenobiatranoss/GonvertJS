package config

import "testing"

func TestConfigHasSourceMap(t *testing.T) {
	if !(Config{SourceMap: true}).HasSourceMap() {
		t.Fatal("expected")
	}
}
