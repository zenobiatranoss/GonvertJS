package parser

import "testing"

func TestTokenIsZero(t *testing.T) {
	if !(Token{}).IsZero() {
		t.Fatal("expected")
	}
}
