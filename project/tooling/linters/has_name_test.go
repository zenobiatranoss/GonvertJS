package linters

import "testing"

func TestRuleHasName(t *testing.T) {
	if !(Rule{Name: "r"}).HasName() {
		t.Fatal("expected")
	}
}
