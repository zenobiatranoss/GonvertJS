package hooks

// HasCommand reports whether hook has command.
func (h Hook) HasCommand() bool { return h.Command != "" }
