package governance

// HasName reports whether role has name.
func (r Role) HasName() bool { return r.Name != "" }
