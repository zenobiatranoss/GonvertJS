package scheduler

// IDs returns task IDs in queue order.
func (q *Queue) IDs() []int64 {
	out := make([]int64, 0, len(q.tasks))
	for _, t := range q.tasks {
		out = append(out, t.ID)
	}
	return out
}
