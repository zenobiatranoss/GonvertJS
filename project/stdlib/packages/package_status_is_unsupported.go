package packages

// IsUnsupported reports whether package status is unsupported.
func (p PackageStatus) IsUnsupported() bool { return p.Status == StatusUnsupported }
