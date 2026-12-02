package environments

// ByPlatform returns environments for a platform.
func ByPlatform(items []Environment, platform string) []Environment {
	var out []Environment
	for _, item := range items {
		if item.Platform == platform {
			out = append(out, item)
		}
	}
	return out
}
