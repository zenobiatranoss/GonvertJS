package contributions

// IsZero reports whether checklist item is zero.
func (i ChecklistItem) IsZero() bool { return i.Label == "" && !i.Required }
