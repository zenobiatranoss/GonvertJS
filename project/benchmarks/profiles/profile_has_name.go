package profiles

// HasName reports whether profile has name.
func (p Profile) HasName() bool { return p.Name != "" }
