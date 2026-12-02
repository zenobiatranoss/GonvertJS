package interfaces

import "testing"

func TestAssertionFields(t *testing.T) {
	a := Assertion{TargetInterface: "I", ConcreteType: "T", TwoValue: false}
	if a.TwoValue {
		t.Fatalf("%#v", a)
	}
}
