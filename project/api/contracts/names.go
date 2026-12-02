package contracts

// Names returns contract names.
func Names(items []Contract) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Name)
	}
	return out
}
