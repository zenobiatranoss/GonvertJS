package packages

// TestingPackages returns test-related package statuses.
func TestingPackages() []PackageStatus {
	return []PackageStatus{
		{Name: "testing", Status: StatusPartial},
		{Name: "testing/quick", Status: StatusUnsupported},
		{Name: "testing/fstest", Status: StatusPartial},
	}
}
