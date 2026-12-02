package versioning

import "testing"

func TestVersionMinor(t *testing.T) {
	v := Version{Minor: 5}
	if v.Minor != 5 {
		t.Fatalf("%#v", v)
	}
}
