package ci

// IsZero reports whether gate is zero.
func (g Gate) IsZero() bool { return g.Name == "" && g.Command == "" && !g.Required }
