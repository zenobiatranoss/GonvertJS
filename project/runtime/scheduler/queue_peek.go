package scheduler

// Peek returns the next task without removing it.
func (q *Queue) Peek() (Task, bool) {
	if len(q.tasks) == 0 {
		return Task{}, false
	}
	return q.tasks[0], true
}
