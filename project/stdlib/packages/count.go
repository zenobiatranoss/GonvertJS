package packages

// CountByStatus counts statuses.
func CountByStatus(items []PackageStatus, status SupportStatus) int {
	return len(FilterByStatus(items, status))
}
