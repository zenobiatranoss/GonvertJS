package hooks

import "testing"

func TestRegistry(t *testing.T) {
	var r Registry
	r.Add(Hook{Name: "pre-commit", Event: "pre-commit", Command: "go test ./..."})
	if len(r.List()) != 1 {
		t.Fatal("expected hook")
	}
}
