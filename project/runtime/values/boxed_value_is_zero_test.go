package values

import "testing"

func TestBoxedValueIsZero(t *testing.T) {
	if !(BoxedValue{}).IsZero() {
		t.Fatal("expected")
	}
}
