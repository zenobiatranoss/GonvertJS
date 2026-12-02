package linters

// HasName reports whether rule has name.
func (r Rule) HasName() bool { return r.Name != "" }
