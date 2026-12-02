package threatmodels

// IDs returns threat IDs.
func IDs(items []Threat) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	return out
}
