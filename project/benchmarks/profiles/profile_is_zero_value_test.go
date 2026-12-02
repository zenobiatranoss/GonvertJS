package profiles

import "testing"

func TestProfileIsZeroValue(t *testing.T) {
	if !(Profile{}).IsZeroValue() {
		t.Fatal("expected")
	}
}
