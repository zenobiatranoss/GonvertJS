package public

import "testing"

func TestVersionMajor(t *testing.T) {
	v := Version{Major: 2}
	if v.Major != 2 {
		t.Fatalf("%#v", v)
	}
}
