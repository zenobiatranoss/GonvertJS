package contracts

import "testing"

func TestViolation(t *testing.T) {
	v := &Violation{Contract: "c1", Message: "broken"}
	if v.Error() != "c1: broken" {
		t.Fatalf("got %q", v.Error())
	}
}
