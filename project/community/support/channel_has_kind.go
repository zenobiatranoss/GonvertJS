package support

// HasKind reports whether channel has kind.
func (c Channel) HasKind() bool { return c.Kind != "" }
