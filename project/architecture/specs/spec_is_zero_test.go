package specs

import "testing"

func TestSpecIsZero(t *testing.T) {
	if !(Spec{}).IsZero() {
		t.Fatal("expected")
	}
}
