package packages

// LookupStatus finds a package status by name.
func LookupStatus(items []PackageStatus, name string) (PackageStatus, bool) {
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return PackageStatus{}, false
}
