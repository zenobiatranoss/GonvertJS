package versioning

import "testing"

func TestBump(t *testing.T) {
	v := Version{Major: 1, Minor: 2, Patch: 3}
	if got := Bump(v, BumpPatch).String(); got != "1.2.4" {
		t.Fatalf("got %s", got)
	}
	if got := Bump(v, BumpMinor).String(); got != "1.3.0" {
		t.Fatalf("got %s", got)
	}
	if got := Bump(v, BumpMajor).String(); got != "2.0.0" {
		t.Fatalf("got %s", got)
	}
}
