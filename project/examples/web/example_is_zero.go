package web

// IsZero reports whether example is zero.
func (e Example) IsZero() bool { return e.Name == "" && e.Path == "" && e.Description == "" }
