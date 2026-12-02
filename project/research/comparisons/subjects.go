package comparisons

// Subjects returns comparison subjects.
func Subjects(items []Comparison) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Subject)
	}
	return out
}
