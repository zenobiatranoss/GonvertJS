package profiles

// HasFormat reports whether any profile has format.
func HasFormat(items []Profile, format string) bool {
	for _, item := range items {
		if item.Format == format {
			return true
		}
	}
	return false
}
