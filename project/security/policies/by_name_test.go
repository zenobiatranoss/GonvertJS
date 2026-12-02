package policies

import "testing"

func TestByName(t *testing.T) {
	var r Registry
	r.Add(Policy{Name: "p"})
	p, ok := r.ByName("p")
	if !ok || p.Name != "p" {
		t.Fatalf("%#v %v", p, ok)
	}
}
