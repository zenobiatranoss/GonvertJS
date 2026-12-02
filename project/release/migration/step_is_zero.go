package migration

// IsZero reports whether step is zero.
func (s Step) IsZero() bool { return s.From == "" && s.To == "" && s.Description == "" }
