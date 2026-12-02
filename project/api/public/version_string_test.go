package public

import "testing"

func TestVersionString(t *testing.T) {
	v := Version{Major: 1, Minor: 2, Patch: 3, Label: "alpha"}
	if v.String() != "1.2.3-alpha" {
		t.Fatalf("%q", v.String())
	}
}
