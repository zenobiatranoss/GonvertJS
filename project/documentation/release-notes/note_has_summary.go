package releasenotes

// HasSummary reports whether note has summary.
func (n Note) HasSummary() bool { return n.Summary != "" }
