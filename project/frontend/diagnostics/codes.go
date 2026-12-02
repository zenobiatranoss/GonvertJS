package diagnostics

// Codes returns diagnostic codes.
func (c *Collector) Codes() []string {
	out := make([]string, 0, len(c.items))
	for _, item := range c.items {
		out = append(out, item.Code)
	}
	return out
}
