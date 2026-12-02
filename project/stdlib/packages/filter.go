package packages

// FilterByStatus returns statuses matching the requested status.
func FilterByStatus(items []PackageStatus, status SupportStatus) []PackageStatus {
	var out []PackageStatus
	for _, item := range items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}
