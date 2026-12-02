package proposals

// Titles returns proposal titles.
func Titles(items []Proposal) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Title)
	}
	return out
}
