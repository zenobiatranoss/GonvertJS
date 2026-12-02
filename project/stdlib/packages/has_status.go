package packages

// HasStatus reports whether any package has the status.
func HasStatus(items []PackageStatus, status SupportStatus) bool {
	for _, item := range items {
		if item.Status == status {
			return true
		}
	}
	return false
}
