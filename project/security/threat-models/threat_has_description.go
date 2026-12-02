package threatmodels

// HasDescription reports whether threat has description.
func (t Threat) HasDescription() bool { return t.Description != "" }
