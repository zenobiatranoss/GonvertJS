package advanced

import "testing"

func TestExampleHasPath(t *testing.T) {
	if !(Example{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
