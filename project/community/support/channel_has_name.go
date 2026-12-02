package support

// HasName reports whether channel has name.
func (c Channel) HasName() bool { return c.Name != "" }
