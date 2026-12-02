package values

import "testing"

func TestBoxTypeName(t *testing.T) {
	b := BoxedValue{TypeName: "int"}
	if b.TypeName != "int" {
		t.Fatalf("%#v", b)
	}
}
