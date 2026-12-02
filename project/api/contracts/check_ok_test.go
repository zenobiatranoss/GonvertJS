package contracts

import "testing"

func TestCheckResultOK(t *testing.T) {
	r := CheckResult{OK: true}
	if !r.OK {
		t.Fatalf("%#v", r)
	}
}
