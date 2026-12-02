package scheduler

// Empty reports whether queue is empty.
func (q *Queue) Empty() bool { return len(q.tasks) == 0 }
