package releasenotes

// HasVersionSummary reports whether note has version and summary.
func (n Note) HasVersionSummary() bool { return n.Version != "" && n.Summary != "" }
