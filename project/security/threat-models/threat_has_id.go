package threatmodels

// HasID reports whether threat has ID.
func (t Threat) HasID() bool { return t.ID != "" }
