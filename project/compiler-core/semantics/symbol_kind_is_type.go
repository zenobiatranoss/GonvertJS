package semantics

// IsType reports whether symbol kind is type.
func (k SymbolKind) IsType() bool { return k == SymbolType }
