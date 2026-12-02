package versioning

import "testing"

func TestVersionFields(t *testing.T) {
	v := Version{Major: 0, Minor: 1, Patch: 0}
	if v.Major != 0 {
		t.Fatalf("%#v", v)
	}
}
