package shims

// HasSymbols reports whether shim has symbols.
func (s Shim) HasSymbols() bool { return len(s.Symbols) > 0 }
