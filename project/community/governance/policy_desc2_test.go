package governance

import "testing"

func TestPolicyDesc2(t *testing.T) {
	p := Policy{Description: "d"}
	if p.Description != "d" {
		t.Fatalf("%#v", p)
	}
}
