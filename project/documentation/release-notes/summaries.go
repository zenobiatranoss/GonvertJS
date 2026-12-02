package releasenotes

// Summaries returns note summaries.
func Summaries(items []Note) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Summary)
	}
	return out
}
