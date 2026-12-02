package support

import "testing"

func TestChannelIsZero(t *testing.T) {
	if !(Channel{}).IsZero() {
		t.Fatal("expected")
	}
}
