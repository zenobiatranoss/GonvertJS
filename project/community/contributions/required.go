package contributions

// Required returns required checklist items.
func Required(items []ChecklistItem) []ChecklistItem {
	var out []ChecklistItem
	for _, item := range items {
		if item.Required {
			out = append(out, item)
		}
	}
	return out
}
