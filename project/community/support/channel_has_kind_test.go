package support

import "testing"

func TestChannelHasKind(t *testing.T) {
	if !(Channel{Kind: "chat"}).HasKind() {
		t.Fatal("expected")
	}
}
