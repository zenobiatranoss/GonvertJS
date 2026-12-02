package hooks

// IsZero reports whether hook is zero.
func (h Hook) IsZero() bool { return h.Name == "" && h.Event == "" && h.Command == "" }
