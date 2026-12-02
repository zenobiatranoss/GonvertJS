package config

import "testing"

func TestValidateBad(t *testing.T) {
	if err := Validate(Config{ModuleFormat: "x"}); err == nil {
		t.Fatal("expected error")
	}
}
