package specs

// HasID reports whether spec has ID.
func (s Spec) HasID() bool { return s.ID != "" }
