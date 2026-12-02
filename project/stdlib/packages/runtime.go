package packages

// RuntimePackages returns runtime-related package statuses.
func RuntimePackages() []PackageStatus {
	return []PackageStatus{
		{Name: "reflect", Status: StatusPartial},
		{Name: "runtime", Status: StatusPartial},
		{Name: "time", Status: StatusPartial},
		{Name: "sync", Status: StatusPartial},
		{Name: "sync/atomic", Status: StatusPartial},
	}
}
