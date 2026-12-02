package governance

import "testing"

func TestRegistry(t *testing.T) {
	var r Registry
	r.Add(Role{Name: "maintainer"})
	if len(r.List()) != 1 {
		t.Fatal("expected role")
	}
}
