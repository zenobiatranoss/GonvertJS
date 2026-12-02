package unit

import "testing"

func TestSuiteCases(t *testing.T) {
	s := Suite{Cases: []Case{{}}}
	if len(s.Cases) != 1 {
		t.Fatalf("%#v", s)
	}
}
