package contracts

// HasVersion reports whether contract has version.
func (c Contract) HasVersion() bool { return c.Version != "" }
