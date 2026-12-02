package interfaces

import "testing"

func TestAssertionErrorFields(t *testing.T) {
	e := &AssertionError{Interface: "I", Concrete: "C"}
	if e.Interface != "I" {
		t.Fatalf("%#v", e)
	}
}
