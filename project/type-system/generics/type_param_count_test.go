package generics

import "testing"

func TestInstantiationArgCount(t *testing.T) {
	i := Instantiation{Args: []string{"a"}}
	if i.ArgCount() != 1 {
		t.Fatal(i.ArgCount())
	}
}
