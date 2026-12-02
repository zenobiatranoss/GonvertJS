package releasenotes

// HasPathField reports whether note has path.
func (n Note) HasPathField() bool { return n.Path != "" }
