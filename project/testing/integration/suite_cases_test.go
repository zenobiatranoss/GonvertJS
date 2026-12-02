package integration

import "testing"

func TestSuiteCases(t *testing.T) {
	s := Suite{Cases: []Case{{}, {}}}
	if len(s.Cases) != 2 {
		t.Fatalf("%#v", s)
	}
}
