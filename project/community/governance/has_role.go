package governance

// HasRole reports whether a role name exists.
func HasRole(items []Role, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}
