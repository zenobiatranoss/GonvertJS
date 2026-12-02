package codegen

import "testing"

func TestUnitNames(t *testing.T) {
	if UnitNames([]Unit{{Package: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
