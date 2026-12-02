package shims

// HasPackage reports whether package exists.
func HasPackage(items []Shim, pkg string) bool {
	for _, item := range items {
		if item.Package == pkg {
			return true
		}
	}
	return false
}
