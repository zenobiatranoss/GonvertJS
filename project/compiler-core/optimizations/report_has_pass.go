package optimizations

// HasPass reports whether report has pass name.
func (r Report) HasPass() bool { return r.Pass != "" }
