package specs

// HasScope reports whether spec has scope.
func (s Spec) HasScope() bool { return s.Scope != "" }
