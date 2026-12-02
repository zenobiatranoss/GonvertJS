package policies

import "testing"

func TestPolicyDesc(t *testing.T) {
	p := Policy{Description: "d"}
	if p.Description != "d" {
		t.Fatalf("%#v", p)
	}
}
