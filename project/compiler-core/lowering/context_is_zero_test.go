package lowering

import "testing"

func TestContextIsZero(t *testing.T) {
	if !(Context{}).IsZero() {
		t.Fatal("expected")
	}
}
