package governance

import "testing"

func TestRole(t *testing.T) {
	r := Role{Name: "maintainer", Permissions: []string{"merge"}}
	if r.Name == "" || len(r.Permissions) == 0 {
		t.Fatalf("unexpected: %#v", r)
	}
}
