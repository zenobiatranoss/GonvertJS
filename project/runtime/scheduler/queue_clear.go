package scheduler

// Clear removes all tasks.
func (q *Queue) Clear() { q.tasks = nil }
