package reflection

// HasKind reports whether type info has kind.
func (t TypeInfo) HasKind() bool { return t.Kind != "" }
