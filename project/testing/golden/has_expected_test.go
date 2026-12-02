package golden

import "testing"

func TestHasExpected(t *testing.T) {
	if !(Case{Expected: "x"}).HasExpected() {
		t.Fatal("expected")
	}
}
