package specs

import "testing"

func TestSpecHasStatus(t *testing.T) {
	if !(Spec{Status: "draft"}).HasStatus() {
		t.Fatal("expected")
	}
}
