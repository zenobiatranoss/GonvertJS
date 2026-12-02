package versioning

import "testing"

func TestBumpPatchDirect(t *testing.T) {
	v := Bump(Version{0, 0, 1}, BumpPatch)
	if v.Patch != 2 {
		t.Fatalf("%#v", v)
	}
}
