package support

import "testing"

func TestChannelHasName(t *testing.T) {
	if !(Channel{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
