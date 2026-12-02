package audits

// HasScope reports whether audit has scope.
func (a Audit) HasScope() bool { return a.Scope != "" }
