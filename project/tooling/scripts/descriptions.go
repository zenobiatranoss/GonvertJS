package scripts

// Descriptions returns script descriptions.
func Descriptions(items []Script) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Description)
	}
	return out
}
