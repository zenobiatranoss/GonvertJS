package ci

import "testing"

func TestGateCount(t *testing.T) {
	if GateCount([]Gate{{}, {}}) != 2 {
		t.Fatal("bad")
	}
}
