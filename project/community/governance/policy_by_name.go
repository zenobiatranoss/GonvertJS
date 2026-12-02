package governance

// PolicyByName returns a policy by name.
func PolicyByName(items []Policy, name string) (Policy, bool) {
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return Policy{}, false
}
