package values

import "testing"

func TestBoxedValueFields(t *testing.T) {
	b := BoxedValue{TypeName: "t", Concrete: 1}
	if b.TypeName != "t" {
		t.Fatalf("%#v", b)
	}
}
