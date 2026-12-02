package specs

import "testing"

func TestSpecFields(t *testing.T) {
	s := Spec{ID: "1", Title: "t", Scope: "s", Status: "draft"}
	if s.ID != "1" {
		t.Fatalf("%#v", s)
	}
}
