package diagnostics

// Count returns the number of diagnostics.
func (c *Collector) Count() int { return len(c.items) }
