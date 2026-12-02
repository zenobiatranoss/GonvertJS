package interop

import "testing"

func TestCapability(t *testing.T) {
	c := Capability{Name: "fetch", Supported: true}
	if !c.Supported {
		t.Fatalf("unexpected: %#v", c)
	}
}
