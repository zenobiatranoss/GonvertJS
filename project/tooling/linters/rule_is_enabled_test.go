package linters

import "testing"

func TestRuleIsEnabled(t *testing.T) {
	if !(Rule{Enabled: true}).IsEnabled() {
		t.Fatal("expected")
	}
}
