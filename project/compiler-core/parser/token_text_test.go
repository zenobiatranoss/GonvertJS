package parser

import "testing"

func TestTokenIsEmpty(t *testing.T) {
	if !(Token{}).IsEmpty() {
		t.Fatal("expected")
	}
	if (Token{Value: "x"}).IsEmpty() {
		t.Fatal("not empty")
	}
}
