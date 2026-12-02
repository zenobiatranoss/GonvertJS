package advanced

import "testing"

func TestExampleHasName(t *testing.T) {
	if !(Example{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
