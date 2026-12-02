package scheduler

// IsRunning reports whether task is running.
func (t Task) IsRunning() bool { return t.State == TaskRunning }
