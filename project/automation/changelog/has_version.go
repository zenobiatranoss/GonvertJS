package changelog

// HasVersion reports whether a version exists.
func (c *Changelog) HasVersion(version string) bool {
	for _, item := range c.items {
		if item.Version == version {
			return true
		}
	}
	return false
}
