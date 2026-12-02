package diagnostics

// MessagesByCode returns messages for a code.
func (c *Collector) MessagesByCode(code string) []string {
	var out []string
	for _, item := range c.items {
		if item.Code == code {
			out = append(out, item.Message)
		}
	}
	return out
}
