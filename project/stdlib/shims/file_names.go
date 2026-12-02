package shims

// Files returns shim file names.
func Files(items []Shim) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.File)
	}
	return out
}
