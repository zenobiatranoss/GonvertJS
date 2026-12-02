package codegen

import "testing"

func TestOutput(t *testing.T) {
	o := Output{Path: "out.js", Content: []byte("x")}
	if o.Path == "" {
		t.Fatalf("%#v", o)
	}
}
