package cli

// IsZero reports whether command is zero.
func (c Command) IsZero() bool { return c.Name == "" && c.Description == "" }
