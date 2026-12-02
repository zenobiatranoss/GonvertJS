package unit

import "testing"

func TestSuite(t *testing.T) {
	s := Suite{Name: "smoke", Cases: []Case{{Name: "a"}}}
	if s.Name != "smoke" || len(s.Cases) != 1 {
		t.Fatalf("unexpected: %#v", s)
	}
}
