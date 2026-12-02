package packages

// HasName reports whether package status has name.
func (p PackageStatus) HasName() bool { return p.Name != "" }
