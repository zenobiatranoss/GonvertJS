package policies

// HasNameField reports whether policy has name.
func (p Policy) HasNameField() bool { return p.Name != "" }
