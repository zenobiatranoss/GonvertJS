package config

import "testing"

func TestValidateEmpty(t *testing.T) {
	if err := Validate(Config{}); err == nil {
		t.Fatal("expected error")
	}
}
