package generators

// HasOutput reports whether contract has output.
func (c Contract) HasOutput() bool { return c.Output != "" }
