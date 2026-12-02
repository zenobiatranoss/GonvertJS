package ir

import "testing"

func TestFunctionName(t *testing.T) {
	f := Function{Name: "main"}
	if f.Name != "main" {
		t.Fatalf("%#v", f)
	}
}
