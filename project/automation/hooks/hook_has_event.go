package hooks

// HasEvent reports whether hook has event.
func (h Hook) HasEvent() bool { return h.Event != "" }
