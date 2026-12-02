package parser

import "testing"

func TestTokenHasLine(t *testing.T) {
	if !(Token{Line: 1}).HasLine() {
		t.Fatal("expected")
	}
}
