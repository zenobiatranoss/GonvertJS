package reference

// Summaries returns entry summaries.
func Summaries(items []Entry) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Summary)
	}
	return out
}
