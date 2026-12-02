package checklists

// CompleteCount returns number of done items.
func (r Run) CompleteCount() int {
	n := 0
	for _, item := range r.Items {
		if item.Done {
			n++
		}
	}
	return n
}
