package interop

import "testing"

func TestCapabilityIsSupported(t *testing.T) {
	if !(Capability{Supported: true}).IsSupported() {
		t.Fatal("expected")
	}
}
