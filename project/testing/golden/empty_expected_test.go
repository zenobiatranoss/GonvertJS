package golden

import "testing"

func TestEmptyExpected(t *testing.T) {
	if !(Case{}).EmptyExpected() {
		t.Fatal("expected")
	}
}
