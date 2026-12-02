package audits

// IDs returns audit IDs.
func IDs(items []Audit) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	return out
}
