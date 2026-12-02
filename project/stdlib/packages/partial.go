package packages

// Partial returns partial package statuses.
func Partial(items []PackageStatus) []PackageStatus {
	return FilterByStatus(items, StatusPartial)
}
