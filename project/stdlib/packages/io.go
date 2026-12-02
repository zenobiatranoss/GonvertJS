package packages

// IOPackages returns I/O-related package statuses.
func IOPackages() []PackageStatus {
	return []PackageStatus{
		{Name: "io", Status: StatusPartial},
		{Name: "io/fs", Status: StatusPartial},
		{Name: "bufio", Status: StatusPartial},
		{Name: "os", Status: StatusPartial},
		{Name: "path/filepath", Status: StatusPartial},
	}
}
