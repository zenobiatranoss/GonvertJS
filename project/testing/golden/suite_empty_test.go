package golden

import "testing"

func TestSuiteEmpty(t *testing.T) {
	s := Suite{Name: "s"}
	if len(s.Cases) != 0 {
		t.Fatalf("%#v", s)
	}
}
