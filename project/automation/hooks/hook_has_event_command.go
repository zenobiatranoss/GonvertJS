package hooks

// HasEventCommand reports whether hook has event and command.
func (h Hook) HasEventCommand() bool { return h.Event != "" && h.Command != "" }
