package governance

import "testing"

func TestRoleNames(t *testing.T) {
	if RoleNames([]Role{{Name: "r"}})[0] != "r" {
		t.Fatal("bad")
	}
}
