package lowering

// IsZero reports whether result is zero.
func (r Result) IsZero() bool { return r.PassName == "" && !r.Changed }
