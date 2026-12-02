package interfaces

import "testing"

func TestImplementationConcrete(t *testing.T) {
	i := Implementation{Concrete: "C"}
	if i.Concrete != "C" {
		t.Fatalf("%#v", i)
	}
}
