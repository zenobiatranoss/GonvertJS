package checklists

// Count returns item count.
func (r Run) Count() int { return len(r.Items) }
