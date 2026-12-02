package releasenotes

// HasVersion reports whether note has version.
func (n Note) HasVersion() bool { return n.Version != "" }
