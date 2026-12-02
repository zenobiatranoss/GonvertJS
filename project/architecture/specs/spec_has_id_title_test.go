package specs

import "testing"

func TestSpecHasIDTitle(t *testing.T) {
	if !(Spec{ID: "1", Title: "t"}).HasIDTitle() {
		t.Fatal("expected")
	}
}
