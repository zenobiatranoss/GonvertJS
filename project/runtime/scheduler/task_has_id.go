package scheduler

// HasID reports whether task has an ID.
func (t Task) HasID() bool { return t.ID != 0 }
