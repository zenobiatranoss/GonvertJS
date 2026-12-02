package packages

// MathPackages returns math-related package statuses.
func MathPackages() []PackageStatus {
	return []PackageStatus{
		{Name: "math", Status: StatusPartial},
		{Name: "math/big", Status: StatusPartial},
		{Name: "math/bits", Status: StatusPartial},
		{Name: "math/rand", Status: StatusPartial},
		{Name: "math/cmplx", Status: StatusPartial},
	}
}
