package generators

// HasName reports whether contract has name.
func (c Contract) HasName() bool { return c.Name != "" }
