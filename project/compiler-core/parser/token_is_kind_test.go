package parser

import "testing"

func TestTokenIsKind(t *testing.T) {
	tk := Token{Kind: TokenIdentifier}
	if !tk.IsKind(TokenIdentifier) {
		t.Fatal("expected")
	}
}
