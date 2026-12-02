package parity

import "testing"

func TestStatusFail(t *testing.T) {
	if StatusFail == "" {
		t.Fatal("empty")
	}
}
