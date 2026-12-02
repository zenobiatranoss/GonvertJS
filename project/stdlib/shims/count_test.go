package shims

import "testing"

func TestCount(t *testing.T) {
	if Count([]Shim{{}}) != 1 {
		t.Fatal("bad")
	}
}
