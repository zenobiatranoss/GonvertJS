package versioning

import "testing"

func TestParsePatch(t *testing.T) {
	v, err := Parse("0.0.9")
	if err != nil || v.Patch != 9 {
		t.Fatalf("%#v %v", v, err)
	}
}
