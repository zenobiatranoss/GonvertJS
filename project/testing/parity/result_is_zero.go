package parity

// IsZero reports whether result is zero.
func (r Result) IsZero() bool { return r.Name == "" && !r.Passed && r.Reason == "" }
