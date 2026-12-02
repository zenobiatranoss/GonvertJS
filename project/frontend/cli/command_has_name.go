package cli

// HasCommand reports whether a command name exists.
func HasCommand(items []Command, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}
