package packages

// Unsupported returns unsupported package statuses.
func Unsupported(items []PackageStatus) []PackageStatus {
	return FilterByStatus(items, StatusUnsupported)
}
