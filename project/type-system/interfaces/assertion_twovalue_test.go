package interfaces

import "testing"

func TestAssertionTwoValue(t *testing.T) {
	a := Assertion{TwoValue: true}
	if !a.TwoValue {
		t.Fatalf("%#v", a)
	}
}
