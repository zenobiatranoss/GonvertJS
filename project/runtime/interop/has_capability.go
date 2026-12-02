package interop

// HasCapability reports whether a capability name exists.
func HasCapability(items []Capability, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}
