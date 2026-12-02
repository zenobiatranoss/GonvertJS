package public

import "testing"

func TestVersionLabel(t *testing.T) {
	v := Version{Major: 1, Minor: 0, Patch: 0, Label: "beta"}
	if v.Label != "beta" {
		t.Fatalf("%#v", v)
	}
}
