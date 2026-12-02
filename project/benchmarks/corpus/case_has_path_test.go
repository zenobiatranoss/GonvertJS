package corpus

import "testing"

func TestCaseHasPath(t *testing.T) {
	if !(Case{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
