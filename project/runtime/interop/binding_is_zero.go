package interop

// IsZero reports whether binding is zero.
func (b Binding) IsZero() bool {
	return b.Package == "" && b.Name == "" && b.Host == "" && b.Symbol == ""
}
