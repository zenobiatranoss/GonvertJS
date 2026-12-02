package changelog

// Versions returns entry versions.
func (c *Changelog) Versions() []string {
	out := make([]string, 0, len(c.items))
	for _, item := range c.items {
		out = append(out, item.Version)
	}
	return out
}
