package generics

import "testing"

func TestInstantiation(t *testing.T) {
	i := Instantiation{Name: "Box", Args: []string{"int"}}
	if i.Name != "Box" || len(i.Args) != 1 || i.Args[0] != "int" {
		t.Fatalf("unexpected: %#v", i)
	}
}
