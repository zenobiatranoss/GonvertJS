package shims

// Packages returns shim package names.
func Packages(items []Shim) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Package)
	}
	return out
}
