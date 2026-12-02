package packages

// HashPackages returns hash-related package statuses.
func HashPackages() []PackageStatus {
	return []PackageStatus{
		{Name: "hash", Status: StatusPartial},
		{Name: "hash/adler32", Status: StatusPartial},
		{Name: "hash/crc32", Status: StatusPartial},
		{Name: "hash/crc64", Status: StatusPartial},
		{Name: "hash/fnv", Status: StatusPartial},
	}
}
