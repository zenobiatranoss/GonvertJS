package reference

// HasPath reports whether a path exists.
func HasPath(items []Entry, path string) bool {
	_, ok := ByPath(items, path)
	return ok
}
