package values

import "testing"

func TestValue(t *testing.T) {
	v := Value{Kind: KindNumber, Type: "int"}
	if v.Kind != KindNumber {
		t.Fatalf("unexpected: %#v", v)
	}
}
