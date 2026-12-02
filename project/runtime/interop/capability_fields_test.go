package interop

import "testing"

func TestCapabilityFields(t *testing.T) {
	c := Capability{Name: "n", Supported: false}
	if c.Supported {
		t.Fatalf("%#v", c)
	}
}
