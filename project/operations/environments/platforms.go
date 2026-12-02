package environments

// Platforms returns unique platforms.
func Platforms(items []Environment) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if item.Platform != "" && !seen[item.Platform] {
			seen[item.Platform] = true
			out = append(out, item.Platform)
		}
	}
	return out
}
