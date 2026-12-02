package corpus

// ByCategory returns cases for a category.
func ByCategory(items []Case, category string) []Case {
	var out []Case
	for _, item := range items {
		if item.Category == category {
			out = append(out, item)
		}
	}
	return out
}
