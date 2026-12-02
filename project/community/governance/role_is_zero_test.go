package governance

import "testing"

func TestRoleIsZero(t *testing.T) {
	if !(Role{}).IsZero() {
		t.Fatal("expected")
	}
}
