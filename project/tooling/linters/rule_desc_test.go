package linters

import "testing"

func TestRuleDesc(t *testing.T) {
	r := Rule{Description: "d"}
	if r.Description != "d" {
		t.Fatalf("%#v", r)
	}
}
