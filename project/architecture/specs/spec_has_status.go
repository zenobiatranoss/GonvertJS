package specs

// HasStatus reports whether spec has status.
func (s Spec) HasStatus() bool { return s.Status != "" }
