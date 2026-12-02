package generics

import "testing"

func TestInstantiationIsZero(t *testing.T) {
	if !(Instantiation{}).IsZero() {
		t.Fatal("expected")
	}
}
