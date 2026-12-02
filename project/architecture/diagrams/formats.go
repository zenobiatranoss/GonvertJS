package diagrams

// Formats returns unique diagram formats.
func Formats(items []Diagram) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if item.Format != "" && !seen[item.Format] {
			seen[item.Format] = true
			out = append(out, item.Format)
		}
	}
	return out
}
