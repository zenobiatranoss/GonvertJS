package diagnostics

// Messages returns diagnostic messages.
func (c *Collector) Messages() []string {
	out := make([]string, 0, len(c.items))
	for _, item := range c.items {
		out = append(out, item.Message)
	}
	return out
}
