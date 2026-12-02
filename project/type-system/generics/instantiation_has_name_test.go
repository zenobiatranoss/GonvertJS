package generics

import "testing"

func TestInstantiationHasName(t *testing.T) {
	if !(Instantiation{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
