package scheduler

// IsBlocked reports whether task is blocked.
func (t Task) IsBlocked() bool { return t.State == TaskBlocked }
