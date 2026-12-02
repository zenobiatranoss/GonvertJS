package hooks

import "testing"

func TestHook(t *testing.T) {
	h := Hook{Name: "pre-push", Event: "pre-push", Command: "go test ./project/..."}
	if h.Name == "" {
		t.Fatalf("unexpected: %#v", h)
	}
}
