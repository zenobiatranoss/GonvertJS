package linters

import "testing"

func TestRuleFields(t *testing.T) {
	r := Rule{Name: "n", Description: "d", Enabled: false}
	if r.Enabled {
		t.Fatalf("%#v", r)
	}
}
