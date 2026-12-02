package migration

// HasDescription reports whether step has description.
func (s Step) HasDescription() bool { return s.Description != "" }
