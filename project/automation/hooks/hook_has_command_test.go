package hooks

import "testing"

func TestHookHasCommand(t *testing.T) {
	if !(Hook{Command: "c"}).HasCommand() {
		t.Fatal("expected")
	}
}
