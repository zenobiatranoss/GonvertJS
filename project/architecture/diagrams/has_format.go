package diagrams

// HasFormat reports whether any diagram has format.
func HasFormat(items []Diagram, format string) bool {
	for _, item := range items {
		if item.Format == format {
			return true
		}
	}
	return false
}
