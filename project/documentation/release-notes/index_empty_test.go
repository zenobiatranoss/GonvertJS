package releasenotes

import "testing"

func TestIndexEmpty(t *testing.T) {
	var i Index
	if len(i.List()) != 0 {
		t.Fatal("expected empty")
	}
}
