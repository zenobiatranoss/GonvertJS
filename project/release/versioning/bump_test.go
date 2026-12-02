package versioning

import "testing"

func TestBumpPatch(t *testing.T) {
	v := Bump(Version{Major: 1, Minor: 2, Patch: 3}, BumpPatch)
	if v.Patch != 4 {
		t.Fatalf("%#v", v)
	}
}
