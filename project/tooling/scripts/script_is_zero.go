package scripts

// IsZero reports whether script is zero.
func (s Script) IsZero() bool { return s.Name == "" && s.Path == "" && s.Description == "" }
