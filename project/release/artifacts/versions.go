package artifacts

// Versions returns artifact versions.
func Versions(items []Artifact) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Version)
	}
	return out
}
