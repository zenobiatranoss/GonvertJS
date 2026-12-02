package reflection

// HasName reports whether type info has name.
func (t TypeInfo) HasName() bool { return t.Name != "" }
