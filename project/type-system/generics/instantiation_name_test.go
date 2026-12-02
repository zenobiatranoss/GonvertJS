package generics

import "testing"

func TestInstantiationName(t *testing.T) {
	i := Instantiation{Name: "N"}
	if i.Name != "N" {
		t.Fatalf("%#v", i)
	}
}
