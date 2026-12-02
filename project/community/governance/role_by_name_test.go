package governance

import "testing"

func TestRoleByName(t *testing.T) {
	r, ok := RoleByName([]Role{{Name: "r"}}, "r")
	if !ok || r.Name != "r" {
		t.Fatalf("%#v %v", r, ok)
	}
}
