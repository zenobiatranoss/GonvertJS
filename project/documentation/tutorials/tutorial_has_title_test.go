package tutorials

import "testing"

func TestTutorialHasTitle(t *testing.T) {
	if !(Tutorial{Title: "t"}).HasTitle() {
		t.Fatal("expected")
	}
}
