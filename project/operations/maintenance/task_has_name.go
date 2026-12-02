package maintenance

// HasName reports whether task has name.
func (t Task) HasName() bool { return t.Name != "" }
