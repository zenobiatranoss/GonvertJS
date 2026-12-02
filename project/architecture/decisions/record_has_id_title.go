package decisions

// HasIDTitle reports whether record has ID and title.
func (r Record) HasIDTitle() bool { return r.ID != "" && r.Title != "" }
