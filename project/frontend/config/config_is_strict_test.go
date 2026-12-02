package config

import "testing"

func TestConfigIsStrict(t *testing.T) {
	if !(Config{Strict: true}).IsStrict() {
		t.Fatal("expected")
	}
}
