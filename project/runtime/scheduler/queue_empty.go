package scheduler

// Empty reports whether the queue is empty.
func (q *Queue) Empty() bool { return len(q.tasks) == 0 }
