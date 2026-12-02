package profiles

// ByFormat returns profiles for a format.
func ByFormat(items []Profile, format string) []Profile {
	var out []Profile
	for _, item := range items {
		if item.Format == format {
			out = append(out, item)
		}
	}
	return out
}
