package versioning

import "testing"

func TestParseMajor(t *testing.T) {
	v, err := Parse("2.0.0")
	if err != nil || v.Major != 2 {
		t.Fatalf("%#v %v", v, err)
	}
}
