package packages

// IsSupported reports whether package status is supported.
func (p PackageStatus) IsSupported() bool { return p.Status == StatusSupported }
