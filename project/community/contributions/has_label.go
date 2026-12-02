package contributions

// HasLabel reports whether label exists.
func HasLabel(items []ChecklistItem, label string) bool {
	for _, item := range items {
		if item.Label == label {
			return true
		}
	}
	return false
}
