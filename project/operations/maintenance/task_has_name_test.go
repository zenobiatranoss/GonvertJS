package maintenance

import "testing"

func TestTaskHasName(t *testing.T) {
	if !(Task{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
