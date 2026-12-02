package scheduler

// Reset clears the queue.
func (q *Queue) Reset() { q.tasks = nil }
