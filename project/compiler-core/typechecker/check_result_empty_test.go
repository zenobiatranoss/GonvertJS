package typechecker

import "testing"

func TestCheckResultEmpty(t *testing.T) {
	r := CheckResult{}
	if len(r.Diagnostics) != 0 {
		t.Fatalf("%#v", r)
	}
}
