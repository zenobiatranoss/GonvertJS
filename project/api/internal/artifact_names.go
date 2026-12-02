package internal

// ArtifactNames returns artifact names.
func ArtifactNames(items []Artifact) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Name)
	}
	return out
}
