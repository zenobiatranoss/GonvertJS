package parser

// IsKind reports whether token has kind.
func (t Token) IsKind(kind TokenKind) bool { return t.Kind == kind }
