package support

// HasChannel reports whether a channel name exists.
func HasChannel(items []Channel, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}
