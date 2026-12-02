package scheduler

// IsReady reports whether task is ready.
func (t Task) IsReady() bool { return t.State == TaskReady }
