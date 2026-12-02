package packages

// Supported returns supported package statuses.
func Supported(items []PackageStatus) []PackageStatus {
	return FilterByStatus(items, StatusSupported)
}
