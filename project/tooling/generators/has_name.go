package generators

// HasName reports whether a contract name is present.
func HasName(items []Contract, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}
