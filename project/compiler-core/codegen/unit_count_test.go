package codegen

import "testing"

func TestUnitCount(t *testing.T) {
	if UnitCount([]Unit{{}, {}}) != 2 {
		t.Fatal("bad")
	}
}
