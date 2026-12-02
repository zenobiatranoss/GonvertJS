package shims

import "testing"

func TestFiles(t *testing.T) {
	if Files([]Shim{{File: "f.js"}})[0] != "f.js" {
		t.Fatal("bad")
	}
}
