package linters

// HasDescription reports whether rule has description.
func (r Rule) HasDescription() bool { return r.Description != "" }
