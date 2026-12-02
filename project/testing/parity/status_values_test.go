package parity

import "testing"

func TestStatusValues(t *testing.T) {
	if StatusPass == StatusFail {
		t.Fatal("same")
	}
}
