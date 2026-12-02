package interfaces

import "testing"

func TestAssertion(t *testing.T) {
	a := Assertion{TargetInterface: "error", ConcreteType: "*MyErr", TwoValue: true}
	if !a.TwoValue || a.TargetInterface != "error" {
		t.Fatalf("unexpected: %#v", a)
	}
}
