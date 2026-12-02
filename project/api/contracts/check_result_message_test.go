package contracts

import "testing"

func TestCheckResultMessage(t *testing.T) {
	r := CheckResult{Message: "m"}
	if r.Message != "m" {
		t.Fatalf("%#v", r)
	}
}
