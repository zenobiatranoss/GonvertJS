package interop

import "testing"

func TestCapabilitySupported(t *testing.T) {
	c := Capability{Supported: true}
	if !c.Supported {
		t.Fatalf("%#v", c)
	}
}
