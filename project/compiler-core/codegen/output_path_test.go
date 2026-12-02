package codegen

import "testing"

func TestOutputPath(t *testing.T) {
	o := Output{Path: "p"}
	if o.Path != "p" {
		t.Fatalf("%#v", o)
	}
}
