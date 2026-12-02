package releasenotes

// IsZero reports whether note is zero.
func (n Note) IsZero() bool { return n.Version == "" && n.Summary == "" && n.Path == "" }
