package migration

// HasFromTo reports whether step has from and to.
func (s Step) HasFromTo() bool { return s.From != "" && s.To != "" }
