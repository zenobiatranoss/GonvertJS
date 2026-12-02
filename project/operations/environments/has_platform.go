package environments

// HasPlatform reports whether a platform exists.
func HasPlatform(items []Environment, platform string) bool {
	for _, item := range items {
		if item.Platform == platform {
			return true
		}
	}
	return false
}
