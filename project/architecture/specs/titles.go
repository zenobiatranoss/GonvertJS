package specs

// Titles returns spec titles.
func Titles(items []Spec) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Title)
	}
	return out
}
