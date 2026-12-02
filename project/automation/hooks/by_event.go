package hooks

// ByEvent returns hooks for an event.
func ByEvent(items []Hook, event string) []Hook {
	var out []Hook
	for _, item := range items {
		if item.Event == event {
			out = append(out, item)
		}
	}
	return out
}
