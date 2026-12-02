package scheduler

// Queue holds ready tasks.
type Queue struct {
	tasks []Task
}

// Push adds a task to the queue.
func (q *Queue) Push(task Task) {
	q.tasks = append(q.tasks, task)
}

// Pop removes the next task from the queue.
func (q *Queue) Pop() (Task, bool) {
	if len(q.tasks) == 0 {
		return Task{}, false
	}
	task := q.tasks[0]
	q.tasks = q.tasks[1:]
	return task, true
}

// Len returns the queue length.
func (q *Queue) Len() int { return len(q.tasks) }
