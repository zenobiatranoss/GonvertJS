package interop

import "testing"

func TestBindingHasSymbol(t *testing.T) {
	if !(Binding{Symbol: "s"}).HasSymbol() {
		t.Fatal("expected")
	}
}
