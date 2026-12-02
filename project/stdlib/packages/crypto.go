package packages

// CryptoPackages returns crypto-related package statuses.
func CryptoPackages() []PackageStatus {
	return []PackageStatus{
		{Name: "crypto", Status: StatusPartial},
		{Name: "crypto/md5", Status: StatusPartial},
		{Name: "crypto/sha1", Status: StatusPartial},
		{Name: "crypto/sha256", Status: StatusPartial},
		{Name: "crypto/sha512", Status: StatusPartial},
		{Name: "crypto/rand", Status: StatusPartial},
	}
}
