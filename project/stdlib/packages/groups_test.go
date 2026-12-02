package packages

import "testing"

func TestDefaultGroups(t *testing.T) {
	groups := DefaultGroups()
	if len(groups) == 0 {
		t.Fatal("expected groups")
	}
	for _, g := range groups {
		if g.Name == "" || len(g.Packages) == 0 {
			t.Fatalf("invalid group: %#v", g)
		}
	}
}
