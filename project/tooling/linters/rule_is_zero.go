package linters

// IsZero reports whether rule is zero.
func (r Rule) IsZero() bool { return r.Name == "" && r.Description == "" && !r.Enabled }
