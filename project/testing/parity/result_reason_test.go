package parity

import "testing"

func TestResultReason(t *testing.T) {
	r := Result{Reason: "r"}
	if r.Reason != "r" {
		t.Fatalf("%#v", r)
	}
}
