package governance

import "testing"

func TestPolicyFields(t *testing.T) {
	p := Policy{Name: "n", Description: "d"}
	if p.Description != "d" {
		t.Fatalf("%#v", p)
	}
}
