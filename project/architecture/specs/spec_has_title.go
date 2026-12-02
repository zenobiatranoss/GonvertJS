package specs

// HasTitle reports whether spec has title.
func (s Spec) HasTitle() bool { return s.Title != "" }
