package specs

// HasIDTitle reports whether spec has ID and title.
func (s Spec) HasIDTitle() bool { return s.ID != "" && s.Title != "" }
