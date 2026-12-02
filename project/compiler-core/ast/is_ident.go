package ast

// IsIdent reports whether node kind is ident.
func IsIdent(kind NodeKind) bool { return kind == KindIdent }
