package governance

import "testing"

func TestPolicyByName(t *testing.T) {
	p, ok := PolicyByName([]Policy{{Name: "p"}}, "p")
	if !ok || p.Name != "p" {
		t.Fatalf("%#v %v", p, ok)
	}
}
