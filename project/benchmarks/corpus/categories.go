package corpus

// Categories returns unique case categories.
func Categories(items []Case) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if item.Category != "" && !seen[item.Category] {
			seen[item.Category] = true
			out = append(out, item.Category)
		}
	}
	return out
}
