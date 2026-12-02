package integration

import "testing"

func TestSuiteName(t *testing.T) {
	s := Suite{Name: "s"}
	if s.Name != "s" {
		t.Fatalf("%#v", s)
	}
}
