package shims

import "testing"

func TestPackages(t *testing.T) {
	if Packages([]Shim{{Package: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
