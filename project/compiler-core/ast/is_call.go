package ast

// IsCall reports whether node kind is a call.
func IsCall(kind NodeKind) bool { return kind == KindCall }
