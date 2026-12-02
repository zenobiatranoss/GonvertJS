package contributions

// RequiredLabels returns labels for required checklist items.
func RequiredLabels(items []ChecklistItem) []string {
	var out []string
	for _, item := range items {
		if item.Required {
			out = append(out, item.Label)
		}
	}
	return out
}
