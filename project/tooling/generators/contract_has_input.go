package generators

// HasInput reports whether contract has input.
func (c Contract) HasInput() bool { return c.Input != "" }
