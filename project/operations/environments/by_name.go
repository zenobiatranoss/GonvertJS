package environments

// ByName returns an environment by name.
func ByName(items []Environment, name string) (Environment, bool) {
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return Environment{}, false
}
