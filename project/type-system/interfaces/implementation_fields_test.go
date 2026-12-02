package interfaces

import "testing"

func TestImplementationFields(t *testing.T) {
	i := Implementation{Concrete: "C", Interface: "I"}
	if i.Interface != "I" {
		t.Fatalf("%#v", i)
	}
}
