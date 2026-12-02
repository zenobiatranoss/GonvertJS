package incidents

// HasID reports whether incident has ID.
func (i Incident) HasID() bool { return i.ID != "" }
