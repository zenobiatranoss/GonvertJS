package versioning

import "testing"

func TestBumpMajor(t *testing.T) {
	v := Bump(Version{1, 2, 3}, BumpMajor)
	if v.Major != 2 || v.Minor != 0 {
		t.Fatalf("%#v", v)
	}
}
