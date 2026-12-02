package parity

// HasReason reports whether result has reason.
func (r Result) HasReason() bool { return r.Reason != "" }
