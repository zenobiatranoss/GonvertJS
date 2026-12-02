package hooks

import "testing"

func TestHookName(t *testing.T) {
	h := Hook{Name: "n"}
	if h.Name != "n" {
		t.Fatalf("%#v", h)
	}
}
