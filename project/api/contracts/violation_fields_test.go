package contracts

import "testing"

func TestViolationFields(t *testing.T) {
	v := &Violation{Contract: "c", Message: "m"}
	if v.Contract != "c" {
		t.Fatalf("%#v", v)
	}
}
