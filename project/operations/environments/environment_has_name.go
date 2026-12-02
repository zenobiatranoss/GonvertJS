package environments

// HasName reports whether environment has name.
func (e Environment) HasName() bool { return e.Name != "" }
