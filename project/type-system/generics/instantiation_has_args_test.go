package generics

import "testing"

func TestInstantiationHasArgs(t *testing.T) {
	if !(Instantiation{Args: []string{"int"}}).HasArgs() {
		t.Fatal("expected")
	}
}
