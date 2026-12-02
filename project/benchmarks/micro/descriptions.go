package micro

// Descriptions returns case descriptions.
func Descriptions(items []Case) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Description)
	}
	return out
}
