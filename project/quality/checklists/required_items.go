package checklists

// RequiredItems returns required items.
func (r Run) RequiredItems() []Item {
	var out []Item
	for _, item := range r.Items {
		if item.Required {
			out = append(out, item)
		}
	}
	return out
}
