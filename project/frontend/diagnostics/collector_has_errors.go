package diagnostics

// HasErrors reports whether any error diagnostic exists.
func (c *Collector) HasErrors() bool {
	for _, d := range c.items {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}
