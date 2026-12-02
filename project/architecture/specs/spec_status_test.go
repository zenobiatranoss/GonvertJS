package specs

import "testing"

func TestSpecStatus(t *testing.T) {
	s := Spec{Status: "draft"}
	if s.Status != "draft" {
		t.Fatalf("%#v", s)
	}
}
