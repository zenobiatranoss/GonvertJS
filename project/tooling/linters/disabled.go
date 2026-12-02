package linters

// Disabled returns disabled rules.
func Disabled(items []Rule) []Rule {
	var out []Rule
	for _, item := range items {
		if !item.Enabled {
			out = append(out, item)
		}
	}
	return out
}
