package internal

// HasName reports whether artifact has name.
func (a Artifact) HasName() bool { return a.Name != "" }
