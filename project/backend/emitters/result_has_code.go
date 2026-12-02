package emitters

// HasCode reports whether result has code.
func (r Result) HasCode() bool { return r.Code != "" }
