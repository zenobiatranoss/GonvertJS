package changelog

// Count returns entry count.
func (c *Changelog) Count() int { return len(c.items) }
