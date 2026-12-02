package migration

// FromVersions returns unique source versions.
func FromVersions(items []Step) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if item.From != "" && !seen[item.From] {
			seen[item.From] = true
			out = append(out, item.From)
		}
	}
	return out
}
