package versioning

import "testing"

func TestBumpMinor(t *testing.T) {
	v := Bump(Version{1, 2, 3}, BumpMinor)
	if v.Minor != 3 || v.Patch != 0 {
		t.Fatalf("%#v", v)
	}
}
