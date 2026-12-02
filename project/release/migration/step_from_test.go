package migration

import "testing"

func TestStepFrom(t *testing.T) {
	s := Step{From: "a"}
	if s.From != "a" {
		t.Fatalf("%#v", s)
	}
}
