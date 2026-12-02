package codegen

import "testing"

func TestResult(t *testing.T) {
	r := Result{Output: Output{Path: "out.js"}}
	if r.Output.Path != "out.js" {
		t.Fatalf("unexpected: %#v", r)
	}
}
