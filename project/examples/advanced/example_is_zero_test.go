package advanced

import "testing"

func TestExampleIsZero(t *testing.T) {
	if !(Example{}).IsZero() {
		t.Fatal("expected")
	}
}
