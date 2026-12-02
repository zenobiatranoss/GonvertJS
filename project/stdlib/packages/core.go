package packages

// CorePackages returns core package statuses.
func CorePackages() []PackageStatus {
	return []PackageStatus{
		{Name: "fmt", Status: StatusPartial},
		{Name: "errors", Status: StatusPartial},
		{Name: "io", Status: StatusPartial},
		{Name: "strings", Status: StatusPartial},
		{Name: "bytes", Status: StatusPartial},
		{Name: "strconv", Status: StatusPartial},
	}
}
