package decisions

// HasID reports whether record has ID.
func (r Record) HasID() bool { return r.ID != "" }
