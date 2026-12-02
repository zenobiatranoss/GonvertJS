package governance

import "testing"

func TestPolicyName(t *testing.T) {
	p := Policy{Name: "n"}
	if p.Name != "n" {
		t.Fatalf("%#v", p)
	}
}
