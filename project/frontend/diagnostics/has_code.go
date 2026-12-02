package diagnostics

// HasCode reports whether any diagnostic has the code.
func (c *Collector) HasCode(code string) bool {
	for _, item := range c.items {
		if item.Code == code {
			return true
		}
	}
	return false
}
