package specs

// IsZero reports whether spec is zero.
func (s Spec) IsZero() bool { return s.ID == "" && s.Title == "" && s.Scope == "" && s.Status == "" }
