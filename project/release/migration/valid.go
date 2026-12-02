package migration

// Valid reports whether a step has from and to.
func (s Step) Valid() bool { return s.From != "" && s.To != "" }
