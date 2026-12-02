package ci

// HasName reports whether gate has name.
func (g Gate) HasName() bool { return g.Name != "" }
