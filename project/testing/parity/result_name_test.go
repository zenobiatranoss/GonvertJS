package parity

import "testing"

func TestResultName(t *testing.T) {
	r := Result{Name: "n"}
	if r.Name != "n" {
		t.Fatalf("%#v", r)
	}
}
