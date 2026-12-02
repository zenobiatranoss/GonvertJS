package emitters

// IsZero reports whether result is zero.
func (r Result) IsZero() bool { return r.Code == "" && !r.Consumed }
