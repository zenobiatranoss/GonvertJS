package packages

// NetPackages returns network-related package statuses.
func NetPackages() []PackageStatus {
	return []PackageStatus{
		{Name: "net", Status: StatusPartial},
		{Name: "net/http", Status: StatusPartial},
		{Name: "net/url", Status: StatusPartial},
	}
}
