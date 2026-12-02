package incidents

// HasStatusField reports whether incident has status.
func (i Incident) HasStatusField() bool { return i.Status != "" }
