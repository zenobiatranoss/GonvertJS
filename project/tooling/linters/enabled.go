package linters

// Enabled returns enabled rules.
func Enabled(items []Rule) []Rule {
	var out []Rule
	for _, item := range items {
		if item.Enabled {
			out = append(out, item)
		}
	}
	return out
}
