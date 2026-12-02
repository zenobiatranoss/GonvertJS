package scheduler

// Count returns queue task count.
func (q *Queue) Count() int { return len(q.tasks) }
