package versioning

import "testing"

func TestBumpKind(t *testing.T) {
	v := Version{Major: 1, Minor: 0, Patch: 0}
	if Bump(v, BumpMajor).String() != "2.0.0" {
		t.Fatal("bad bump")
	}
}
