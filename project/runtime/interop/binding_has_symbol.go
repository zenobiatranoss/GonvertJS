package interop

// HasSymbol reports whether binding has symbol.
func (b Binding) HasSymbol() bool { return b.Symbol != "" }
