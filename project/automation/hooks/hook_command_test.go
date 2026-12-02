package hooks

import "testing"

func TestHookCommand(t *testing.T) {
	h := Hook{Command: "c"}
	if h.Command != "c" {
		t.Fatalf("%#v", h)
	}
}
