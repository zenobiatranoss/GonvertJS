package hooks

import "testing"

func TestHookFields(t *testing.T) {
	h := Hook{Name: "n", Event: "e", Command: "c"}
	if h.Command != "c" {
		t.Fatalf("%#v", h)
	}
}
