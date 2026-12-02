package packages

// Names returns package names from statuses.
func Names(items []PackageStatus) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Name)
	}
	return out
}
