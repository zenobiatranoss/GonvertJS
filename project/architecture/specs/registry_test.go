package specs

import "testing"

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	r.Add(Spec{ID: "S1", Title: "Spec", Scope: "compiler", Status: "draft"})
	s, ok := r.Get("S1")
	if !ok || s.Title != "Spec" {
		t.Fatalf("unexpected: %#v %v", s, ok)
	}
}
