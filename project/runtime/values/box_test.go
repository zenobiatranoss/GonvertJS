package values

import "testing"

func TestBoxedValue(t *testing.T) {
	b := BoxedValue{TypeName: "int", Concrete: 42}
	if b.TypeName != "int" {
		t.Fatalf("got %q", b.TypeName)
	}
	if b.Concrete.(int) != 42 {
		t.Fatal("unexpected concrete")
	}
}
