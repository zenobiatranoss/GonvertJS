package interfaces

// HasName reports whether method has name.
func (m Method) HasName() bool { return m.Name != "" }
