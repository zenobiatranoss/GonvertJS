package linters

import "testing"

func TestRuleIsZero(t *testing.T) {
	if !(Rule{}).IsZero() {
		t.Fatal("expected")
	}
}
