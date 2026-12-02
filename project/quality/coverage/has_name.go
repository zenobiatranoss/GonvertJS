package coverage

// HasName reports whether a report name exists.
func HasName(items []Report, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}
