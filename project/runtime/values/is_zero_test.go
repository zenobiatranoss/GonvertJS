package values

import "testing"

func TestValueIsZero(t *testing.T) {
	if !(Value{}).IsZero() {
		t.Fatal("zero")
	}
	if (Value{Kind: KindBool}).IsZero() {
		t.Fatal("nonzero")
	}
}
