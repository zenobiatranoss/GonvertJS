package tutorials

import "testing"

func TestTutorialIsZero(t *testing.T) {
	if !(Tutorial{}).IsZero() {
		t.Fatal("expected")
	}
}
