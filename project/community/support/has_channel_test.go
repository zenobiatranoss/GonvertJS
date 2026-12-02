package support

import "testing"

func TestHasChannel(t *testing.T) {
	if !HasChannel([]Channel{{Name: "c"}}, "c") {
		t.Fatal("expected")
	}
}
