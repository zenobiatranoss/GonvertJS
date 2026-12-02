package specs

import "testing"

func TestRegistryList(t *testing.T) {
	r := NewRegistry()
	r.Add(Spec{ID: "1"})
	if len(r.List()) != 1 {
		t.Fatal("expected 1")
	}
}
