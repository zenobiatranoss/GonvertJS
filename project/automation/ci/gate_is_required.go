package ci

// IsRequired reports whether gate is required.
func (g Gate) IsRequired() bool { return g.Required }
