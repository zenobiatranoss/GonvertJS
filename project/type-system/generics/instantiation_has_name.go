package generics

// HasName reports whether instantiation has name.
func (i Instantiation) HasName() bool { return i.Name != "" }
