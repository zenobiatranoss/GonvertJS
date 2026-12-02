package javascript

// SourcePaths returns source file paths.
func SourcePaths(items []SourceFile) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Path)
	}
	return out
}
