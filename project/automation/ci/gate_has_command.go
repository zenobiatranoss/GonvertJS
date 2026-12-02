package ci

// HasCommand reports whether gate has command.
func (g Gate) HasCommand() bool { return g.Command != "" }
