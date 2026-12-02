package generics

import "testing"

func TestInstantiationArgs(t *testing.T) {
	i := Instantiation{Name: "M", Args: []string{"string", "int"}}
	if len(i.Args) != 2 {
		t.Fatalf("%#v", i)
	}
}
