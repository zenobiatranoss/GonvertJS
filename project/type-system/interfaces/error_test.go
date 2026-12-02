package interfaces

import "testing"

func TestAssertionError(t *testing.T) {
	e := &AssertionError{Interface: "error", Concrete: "int"}
	if e.Error() == "" {
		t.Fatal("expected message")
	}
}
