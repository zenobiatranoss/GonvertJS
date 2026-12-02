package versioning

import "testing"

func TestString(t *testing.T) {
	v := Version{Major: 1, Minor: 2, Patch: 3}
	if v.String() != "1.2.3" {
		t.Fatalf("%q", v.String())
	}
}
