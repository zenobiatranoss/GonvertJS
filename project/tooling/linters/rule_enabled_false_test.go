package linters

import "testing"

func TestRuleEnabledFalse(t *testing.T) {
	r := Rule{Enabled: false}
	if r.Enabled {
		t.Fatalf("%#v", r)
	}
}
