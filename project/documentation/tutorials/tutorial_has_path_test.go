package tutorials

import "testing"

func TestTutorialHasPath(t *testing.T) {
	if !(Tutorial{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
