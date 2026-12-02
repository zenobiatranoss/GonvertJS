package support

// HasDetails reports whether request has details.
func (r Request) HasDetails() bool { return r.Details != "" }
