package generics

import "testing"

func TestInstantiationArgsLen(t *testing.T) {
	i := Instantiation{Args: []string{"a", "b"}}
	if len(i.Args) != 2 {
		t.Fatalf("%#v", i)
	}
}
