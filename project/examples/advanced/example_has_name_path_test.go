package advanced

import "testing"

func TestExampleHasNamePath(t *testing.T) {
	if !(Example{Name: "n", Path: "p"}).HasNamePath() {
		t.Fatal("expected")
	}
}
