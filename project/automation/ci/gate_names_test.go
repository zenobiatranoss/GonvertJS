package ci

import "testing"

func TestGateNames(t *testing.T) {
	if GateNames([]Gate{{Name: "g"}})[0] != "g" {
		t.Fatal("bad")
	}
}
