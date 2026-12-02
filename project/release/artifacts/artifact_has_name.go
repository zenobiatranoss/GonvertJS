package artifacts

// HasNameField reports whether artifact has name.
func (a Artifact) HasNameField() bool { return a.Name != "" }
