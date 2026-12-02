package hooks

import "testing"

func TestHookHasEventCommand(t *testing.T) {
	if !(Hook{Event: "e", Command: "c"}).HasEventCommand() {
		t.Fatal("expected")
	}
}
