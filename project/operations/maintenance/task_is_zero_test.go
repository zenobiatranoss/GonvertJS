package maintenance

import "testing"

func TestTaskIsZero(t *testing.T) {
	if !(Task{}).IsZero() {
		t.Fatal("expected")
	}
}
