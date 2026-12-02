package profiles

// Formats returns profile formats.
func Formats(items []Profile) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Format)
	}
	return out
}
