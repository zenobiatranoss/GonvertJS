package checklists

// HasLabelValue reports whether item has a non-empty label.
func (i Item) HasLabelValue() bool { return i.Label != "" }
