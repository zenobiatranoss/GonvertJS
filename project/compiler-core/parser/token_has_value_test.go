package parser

import "testing"

func TestTokenHasValue(t *testing.T) {
	if !(Token{Value: "x"}).HasValue() {
		t.Fatal("expected")
	}
}
