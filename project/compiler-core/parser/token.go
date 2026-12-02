package parser

// TokenKind identifies a lexical token category.
type TokenKind string

const (
	TokenEOF        TokenKind = "eof"
	TokenIdentifier TokenKind = "identifier"
	TokenKeyword    TokenKind = "keyword"
	TokenLiteral    TokenKind = "literal"
	TokenOperator   TokenKind = "operator"
	TokenPunct      TokenKind = "punctuation"
	TokenComment    TokenKind = "comment"
)

// Token is a lexical unit produced by tokenization.
type Token struct {
	Kind   TokenKind
	Value  string
	Line   int
	Column int
	Offset int
}
