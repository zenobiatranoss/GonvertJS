package proposals

// HasTitle reports whether proposal has title.
func (p Proposal) HasTitle() bool { return p.Title != "" }
