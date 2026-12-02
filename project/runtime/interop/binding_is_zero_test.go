package interop

import "testing"

func TestBindingIsZero(t *testing.T) {
	if !(Binding{}).IsZero() {
		t.Fatal("expected")
	}
}
