package decisions

// HasStatus reports whether record has status.
func (r Record) HasStatus() bool { return r.Status != "" }
