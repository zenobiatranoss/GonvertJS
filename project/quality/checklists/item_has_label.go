package checklists

// HasLabel reports whether item has label.
func (i Item) HasLabel() bool { return i.Label != "" }
