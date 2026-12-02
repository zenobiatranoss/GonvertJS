package governance

// HasName reports whether policy has name.
func (p Policy) HasName() bool { return p.Name != "" }
