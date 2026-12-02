package migration

// HasFrom reports whether step has from version.
func (s Step) HasFrom() bool { return s.From != "" }
