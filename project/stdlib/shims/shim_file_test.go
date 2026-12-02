package shims

import "testing"

func TestShimFile(t *testing.T) {
	s := Shim{File: "f.js"}
	if s.File != "f.js" {
		t.Fatalf("%#v", s)
	}
}
