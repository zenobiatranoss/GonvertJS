package specs

import "testing"

func TestSpecHasTitle(t *testing.T) {
	if !(Spec{Title: "t"}).HasTitle() {
		t.Fatal("expected")
	}
}
