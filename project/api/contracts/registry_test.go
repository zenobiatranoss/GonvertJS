package contracts

import "testing"

func TestRegistry(t *testing.T) {
	var r Registry
	r.Add(Contract{Name: "c1", Version: "1.0"})
	if len(r.List()) != 1 {
		t.Fatal("expected contract")
	}
}
