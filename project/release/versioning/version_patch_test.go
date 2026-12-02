package versioning

import "testing"

func TestVersionPatch(t *testing.T) {
	v := Version{Patch: 7}
	if v.Patch != 7 {
		t.Fatalf("%#v", v)
	}
}
