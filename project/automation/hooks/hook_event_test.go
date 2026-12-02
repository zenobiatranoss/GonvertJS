package hooks

import "testing"

func TestHookEvent(t *testing.T) {
	h := Hook{Event: "e"}
	if h.Event != "e" {
		t.Fatalf("%#v", h)
	}
}
