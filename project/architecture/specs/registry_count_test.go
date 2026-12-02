package specs

import "testing"

func TestRegistryCount(t *testing.T) {
	r := NewRegistry()
	r.Add(Spec{ID: "1"})
	if r.Count() != 1 {
		t.Fatal(r.Count())
	}
}
