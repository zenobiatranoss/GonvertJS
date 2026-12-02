package parser

import "testing"

func TestTokenValue(t *testing.T) {
	tk := Token{Kind: TokenIdentifier, Value: "x", Line: 1, Column: 1}
	if tk.Value != "x" {
		t.Fatalf("%#v", tk)
	}
}
