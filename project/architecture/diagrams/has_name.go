package diagrams

// HasName reports whether diagram name exists.
func HasName(items []Diagram, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}
