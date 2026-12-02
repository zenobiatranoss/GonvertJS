package micro

// IsZero reports whether case is zero.
func (c Case) IsZero() bool { return c.Name == "" && c.InputPath == "" && c.Description == "" }
