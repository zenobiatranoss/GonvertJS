package checklists

// Pending returns required items that are not done.
func (r Run) Pending() []Item {
	var out []Item
	for _, item := range r.Items {
		if item.Required && !item.Done {
			out = append(out, item)
		}
	}
	return out
}
