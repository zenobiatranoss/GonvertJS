package hooks

import "testing"

func TestHookHasName(t *testing.T) {
	if !(Hook{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
