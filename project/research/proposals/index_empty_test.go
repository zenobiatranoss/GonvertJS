package proposals

import "testing"

func TestIndexEmpty(t *testing.T) {
	var idx Index
	if len(idx.List()) != 0 {
		t.Fatal("expected empty")
	}
}
