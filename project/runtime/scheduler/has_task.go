package scheduler

// HasTask reports whether a task ID exists in the queue.
func (q *Queue) HasTask(id int64) bool {
	for _, t := range q.tasks {
		if t.ID == id {
			return true
		}
	}
	return false
}
