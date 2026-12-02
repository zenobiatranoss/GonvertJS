package generics

import "testing"

func TestInstantiationLen(t *testing.T) {
	i := Instantiation{Args: []string{"x"}}
	if len(i.Args) != 1 {
		t.Fatalf("%#v", i)
	}
}
