package linters

import "testing"

func TestDefaultRules(t *testing.T) {
	if len(DefaultRules()) == 0 {
		t.Fatal("expected rules")
	}
}
