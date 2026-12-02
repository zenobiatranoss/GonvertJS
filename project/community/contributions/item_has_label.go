package contributions

// HasLabelField reports whether item has label.
func (i ChecklistItem) HasLabelField() bool { return i.Label != "" }
