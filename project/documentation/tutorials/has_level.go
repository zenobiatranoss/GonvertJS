package tutorials

// HasLevel reports whether any tutorial has level.
func HasLevel(items []Tutorial, level string) bool {
	for _, item := range items {
		if item.Level == level {
			return true
		}
	}
	return false
}
