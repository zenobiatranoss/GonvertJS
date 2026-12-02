package emitters

import "testing"

func TestResult(t *testing.T) {
	r := Result{Code: "x", Consumed: true}
	if !r.Consumed || r.Code != "x" {
		t.Fatalf("unexpected: %#v", r)
	}
}
