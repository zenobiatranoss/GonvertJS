package corpus

// HasCategory reports whether a category exists.
func HasCategory(items []Case, category string) bool {
	for _, item := range items {
		if item.Category == category {
			return true
		}
	}
	return false
}
