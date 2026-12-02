package audits

// HasIDScope reports whether audit has ID and scope.
func (a Audit) HasIDScope() bool { return a.ID != "" && a.Scope != "" }
