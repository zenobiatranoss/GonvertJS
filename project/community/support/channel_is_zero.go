package support

// IsZero reports whether channel is zero.
func (c Channel) IsZero() bool { return c.Name == "" && c.URL == "" && c.Kind == "" }
