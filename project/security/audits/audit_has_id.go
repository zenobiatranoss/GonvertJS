package audits

// HasIDField reports whether audit has ID.
func (a Audit) HasIDField() bool { return a.ID != "" }
