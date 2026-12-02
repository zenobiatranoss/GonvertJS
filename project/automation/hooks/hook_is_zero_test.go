package hooks

import "testing"

func TestHookIsZero(t *testing.T) {
	if !(Hook{}).IsZero() {
		t.Fatal("expected")
	}
}
