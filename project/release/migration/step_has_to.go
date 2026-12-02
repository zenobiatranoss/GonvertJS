package migration

// HasTo reports whether step has target version.
func (s Step) HasTo() bool { return s.To != "" }
