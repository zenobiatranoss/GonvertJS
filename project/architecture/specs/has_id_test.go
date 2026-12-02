package specs

import "testing"

func TestSpecHasID(t *testing.T) {
	if !(Spec{ID: "1"}).HasID() {
		t.Fatal("expected")
	}
}
