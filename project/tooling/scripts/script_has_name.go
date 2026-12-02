package scripts

// HasName reports whether script has name.
func (s Script) HasName() bool { return s.Name != "" }
