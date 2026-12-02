package profiles

import "testing"

func TestProfileIsZero(t *testing.T) {
	if !(Profile{}).IsZero() {
		t.Fatal("expected")
	}
}
