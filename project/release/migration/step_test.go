package migration

import "testing"

func TestStep(t *testing.T) {
	s := Step{From: "a", To: "b", Description: "d"}
	if s.From != "a" {
		t.Fatalf("%#v", s)
	}
}
