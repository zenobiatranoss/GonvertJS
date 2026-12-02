package golden

import "testing"

func TestCaseIsZero(t *testing.T) {
	if !(Case{}).IsZero() {
		t.Fatal("expected")
	}
}
