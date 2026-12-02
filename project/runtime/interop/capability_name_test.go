package interop

import "testing"

func TestCapabilityName(t *testing.T) {
	c := Capability{Name: "n"}
	if c.Name != "n" {
		t.Fatalf("%#v", c)
	}
}
