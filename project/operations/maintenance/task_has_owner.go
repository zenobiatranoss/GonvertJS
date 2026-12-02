package maintenance

// HasOwnerField reports whether task has owner.
func (t Task) HasOwnerField() bool { return t.Owner != "" }
