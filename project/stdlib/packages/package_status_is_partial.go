package packages

// IsPartial reports whether package status is partial.
func (p PackageStatus) IsPartial() bool { return p.Status == StatusPartial }
