package policies

import "testing"

func TestRegistryClear(t *testing.T) {
	var r Registry
	r.Add(Policy{})
	r.Clear()
	if r.Count() != 0 {
		t.Fatal(r.Count())
	}
}
