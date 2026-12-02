package values

import "testing"

func TestBoxConcrete(t *testing.T) {
	b := BoxedValue{Concrete: "x"}
	if b.Concrete.(string) != "x" {
		t.Fatalf("%#v", b)
	}
}
