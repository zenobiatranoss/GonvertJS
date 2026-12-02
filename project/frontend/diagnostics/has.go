package diagnostics

// Has reports whether any diagnostics exist.
func (c *Collector) Has() bool { return len(c.items) > 0 }
