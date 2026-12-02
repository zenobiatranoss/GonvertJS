package artifacts

// HasName reports whether an artifact name exists.
func HasName(items []Artifact, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}
