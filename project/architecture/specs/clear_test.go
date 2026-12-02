package specs

import "testing"

func TestRegistryClear(t *testing.T) {
	r := NewRegistry()
	r.Add(Spec{ID: "1"})
	r.Clear()
	if r.Count() != 0 {
		t.Fatal(r.Count())
	}
}
