package codegen

import "testing"

func TestResultOutput(t *testing.T) {
	r := Result{Output: Output{Path: "p"}}
	if r.Output.Path != "p" {
		t.Fatalf("%#v", r)
	}
}
