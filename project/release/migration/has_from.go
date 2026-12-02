package migration

// HasFrom reports whether a source version exists.
func HasFrom(items []Step, from string) bool {
	for _, item := range items {
		if item.From == from {
			return true
		}
	}
	return false
}
