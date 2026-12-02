package generators

// IsZero reports whether contract is zero.
func (c Contract) IsZero() bool {
	return c.Name == "" && c.Input == "" && c.Output == "" && !c.Deterministic
}
