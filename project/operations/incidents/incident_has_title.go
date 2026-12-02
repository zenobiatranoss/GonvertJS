package incidents

// HasTitle reports whether incident has title.
func (i Incident) HasTitle() bool { return i.Title != "" }
