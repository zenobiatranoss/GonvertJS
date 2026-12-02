package interop

import "testing"

func TestBindingHasHost(t *testing.T) {
	if !(Binding{Host: HostNode}).HasHost() {
		t.Fatal("expected")
	}
}
