package releasenotes

// HasPath reports whether note has path.
func (n Note) HasPath() bool { return n.Path != "" }
