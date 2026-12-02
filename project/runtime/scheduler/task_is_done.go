package scheduler

// IsDone reports whether task is done.
func (t Task) IsDone() bool { return t.State == TaskDone }
