package integration

import "testing"

func TestSuite(t *testing.T) {
	s := Suite{Name: "s", Cases: []Case{{Name: "c"}}}
	if len(s.Cases) != 1 {
		t.Fatalf("unexpected: %#v", s)
	}
}
