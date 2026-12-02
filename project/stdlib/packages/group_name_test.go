package packages

import "testing"

func TestGroupName(t *testing.T) {
	g := Group{Name: "n"}
	if g.Name != "n" {
		t.Fatalf("%#v", g)
	}
}
