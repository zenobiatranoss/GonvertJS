package parser

import "testing"

func TestTokenKind(t *testing.T) {
	tk := Token{Kind: TokenKeyword}
	if tk.Kind != TokenKeyword {
		t.Fatalf("%#v", tk)
	}
}
