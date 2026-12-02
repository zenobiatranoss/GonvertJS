package semantics

// IsFunc reports whether symbol kind is func.
func (k SymbolKind) IsFunc() bool { return k == SymbolFunc }
