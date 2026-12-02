package hooks

// HasEvent reports whether an event exists.
func HasEvent(items []Hook, event string) bool {
	for _, item := range items {
		if item.Event == event {
			return true
		}
	}
	return false
}
