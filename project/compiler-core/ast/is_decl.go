package ast

// IsDecl reports whether a node kind is a declaration.
func IsDecl(kind NodeKind) bool { return kind == KindFuncDecl }
