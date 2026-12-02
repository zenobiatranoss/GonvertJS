package hooks

// Events returns hook events.
func Events(items []Hook) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Event)
	}
	return out
}
