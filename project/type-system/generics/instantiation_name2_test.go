package generics

import "testing"

func TestInstantiationName2(t *testing.T) {
	i := Instantiation{Name: "n"}
	if i.Name != "n" {
		t.Fatalf("%#v", i)
	}
}
