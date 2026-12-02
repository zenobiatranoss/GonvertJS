package generators

// IsDeterministic reports whether contract is deterministic.
func (c Contract) IsDeterministic() bool { return c.Deterministic }
