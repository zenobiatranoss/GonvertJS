package cli

import "testing"

func TestFlag(t *testing.T) {
	f := Flag{Name: "out", Description: "output", Default: "out.js"}
	if f.Name != "out" {
		t.Fatalf("%#v", f)
	}
}
