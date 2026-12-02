package changelog

// Latest returns the last entry if present.
func (c *Changelog) Latest() (Entry, bool) {
	if len(c.items) == 0 {
		return Entry{}, false
	}
	return c.items[len(c.items)-1], true
}
