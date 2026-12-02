package contracts

import "testing"

func TestRegistryClear(t *testing.T) {
	var r Registry
	r.Add(Contract{Name: "a"})
	r.Clear()
	if r.Count() != 0 {
		t.Fatal(r.Count())
	}
}
