package golden

// IsZero reports whether case is zero.
func (c Case) IsZero() bool { return c.Name == "" && c.Input == "" && c.Expected == "" }
