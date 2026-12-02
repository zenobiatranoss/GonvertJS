package packages

// AllCategoryPackages returns package statuses from all category helpers.
func AllCategoryPackages() []PackageStatus {
	var out []PackageStatus
	out = append(out, CorePackages()...)
	out = append(out, RuntimePackages()...)
	out = append(out, EncodingPackages()...)
	out = append(out, NetPackages()...)
	out = append(out, CryptoPackages()...)
	out = append(out, MathPackages()...)
	out = append(out, HashPackages()...)
	out = append(out, IOPackages()...)
	out = append(out, TestingPackages()...)
	return out
}
