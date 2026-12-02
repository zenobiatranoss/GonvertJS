package specs

// IDs returns spec IDs.
func IDs(items []Spec) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	return out
}
