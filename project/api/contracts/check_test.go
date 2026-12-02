package contracts

import "testing"

func TestCheckResult(t *testing.T) {
	r := CheckResult{Contract: "c", OK: true}
	if !r.OK || r.Contract != "c" {
		t.Fatalf("unexpected: %#v", r)
	}
}
