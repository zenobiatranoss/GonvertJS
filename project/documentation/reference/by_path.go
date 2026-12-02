package reference

// ByPath returns an entry by path.
func ByPath(items []Entry, path string) (Entry, bool) {
	for _, item := range items {
		if item.Path == path {
			return item, true
		}
	}
	return Entry{}, false
}
