package specs

import "testing"

func TestSpecHasScope(t *testing.T) {
	if !(Spec{Scope: "s"}).HasScope() {
		t.Fatal("expected")
	}
}
