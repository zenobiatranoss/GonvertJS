package checklists

// AllDone reports whether all items are done.
func (r Run) AllDone() bool {
	for _, item := range r.Items {
		if !item.Done {
			return false
		}
	}
	return true
}
