package hooks

// HasName reports whether hook has name.
func (h Hook) HasName() bool { return h.Name != "" }
