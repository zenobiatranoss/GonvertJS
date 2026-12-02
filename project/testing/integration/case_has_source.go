package integration

// HasSource reports whether case has source.
func (c Case) HasSource() bool { return c.Source != "" }
