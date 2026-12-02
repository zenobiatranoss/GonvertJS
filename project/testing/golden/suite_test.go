package golden

import "testing"

func TestSuite(t *testing.T) {
	s := Suite{Name: "g", Cases: []Case{{Name: "c"}}}
	if len(s.Cases) != 1 {
		t.Fatalf("%#v", s)
	}
}
