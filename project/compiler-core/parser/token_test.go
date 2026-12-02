package parser

import "testing"

func TestTokenKinds(t *testing.T) {
	kinds := []TokenKind{TokenEOF, TokenIdentifier, TokenKeyword, TokenLiteral, TokenOperator, TokenPunct, TokenComment}
	for _, k := range kinds {
		if k == "" {
			t.Fatal("empty kind")
		}
	}
}
