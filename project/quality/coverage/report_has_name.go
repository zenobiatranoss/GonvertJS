package coverage

// HasNameField reports whether report has name.
func (r Report) HasNameField() bool { return r.Name != "" }
