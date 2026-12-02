package packages

// IsZero reports whether package status is zero.
func (p PackageStatus) IsZero() bool { return p.Name == "" && p.Status == "" && p.Notes == "" }
