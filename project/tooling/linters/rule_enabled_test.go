package linters

import "testing"

func TestRuleEnabled(t *testing.T) {
	r := Rule{Enabled: true}
	if !r.Enabled {
		t.Fatal("expected enabled")
	}
}
