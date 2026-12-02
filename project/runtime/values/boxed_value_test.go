package values

import "testing"

func TestBoxedValueConcreteNil(t *testing.T) {
	b := BoxedValue{TypeName: "any"}
	if b.Concrete != nil {
		t.Fatalf("%#v", b)
	}
}
