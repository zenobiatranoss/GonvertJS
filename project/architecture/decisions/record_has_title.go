package decisions

// HasTitle reports whether record has title.
func (r Record) HasTitle() bool { return r.Title != "" }
