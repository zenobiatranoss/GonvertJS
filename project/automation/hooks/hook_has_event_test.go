package hooks

import "testing"

func TestHookHasEvent(t *testing.T) {
	if !(Hook{Event: "e"}).HasEvent() {
		t.Fatal("expected")
	}
}
