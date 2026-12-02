package parser

import "testing"

func TestTokenKindString(t *testing.T) {
	if TokenIdentifier.String() != "identifier" {
		t.Fatal(TokenIdentifier.String())
	}
}
