package governance

import "testing"

func TestRoleFields(t *testing.T) {
	r := Role{Name: "n", Permissions: []string{"p"}}
	if r.Name != "n" {
		t.Fatalf("%#v", r)
	}
}
