package flaketriage

// HasStatus reports whether any flake has status.
func HasStatus(items []Flake, status Status) bool {
	for _, item := range items {
		if item.Status == string(status) {
			return true
		}
	}
	return false
}
