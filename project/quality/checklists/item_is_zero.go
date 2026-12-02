package checklists

// IsZero reports whether item is zero.
func (i Item) IsZero() bool { return i.Label == "" && !i.Required && !i.Done }
