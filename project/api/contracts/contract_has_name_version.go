package contracts

// HasNameVersion reports whether contract has name and version.
func (c Contract) HasNameVersion() bool { return c.Name != "" && c.Version != "" }
