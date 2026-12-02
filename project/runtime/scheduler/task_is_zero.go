package scheduler

// IsZero reports whether task is zero.
func (t Task) IsZero() bool { return t.ID == 0 && t.Name == "" && t.State == "" }
