package governance

import "testing"

func TestRoleHasName(t *testing.T) {
	if !(Role{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
