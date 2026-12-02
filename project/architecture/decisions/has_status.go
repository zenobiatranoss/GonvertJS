package decisions

// HasStatus reports whether any record has status.
func HasStatus(items []Record, status Status) bool {
	for _, item := range items {
		if item.Status == status {
			return true
		}
	}
	return false
}
