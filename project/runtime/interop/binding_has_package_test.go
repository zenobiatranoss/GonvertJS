package interop

import "testing"

func TestBindingHasPackage(t *testing.T) {
	if !(Binding{Package: "p"}).HasPackage() {
		t.Fatal("expected")
	}
}
