package advanced

// ByName returns an example by name.
func ByName(items []Example, name string) (Example, bool) {
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return Example{}, false
}
