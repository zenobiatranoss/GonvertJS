package cli

import "testing"

func TestOptions(t *testing.T) {
	o := Options{Input: "main.go", Output: "out.js", Module: "commonjs"}
	if o.Input != "main.go" {
		t.Fatalf("unexpected: %#v", o)
	}
}
