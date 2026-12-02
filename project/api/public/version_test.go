package public

import "testing"

func TestVersion(t *testing.T) {
	v := Version{Major: 0, Minor: 1, Patch: 0, Label: "alpha"}
	if v.Major != 0 || v.Label != "alpha" {
		t.Fatalf("unexpected: %#v", v)
	}
}
