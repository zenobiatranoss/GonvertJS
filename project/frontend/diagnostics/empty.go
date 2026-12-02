package diagnostics

// Empty reports whether no diagnostics exist.
func (c *Collector) Empty() bool { return len(c.items) == 0 }
