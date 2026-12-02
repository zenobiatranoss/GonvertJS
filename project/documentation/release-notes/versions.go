package releasenotes

// Versions returns note versions.
func Versions(items []Note) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Version)
	}
	return out
}
