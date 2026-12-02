package versioning

// Greater reports whether v is greater than other.
func (v Version) Greater(other Version) bool { return Compare(v, other) > 0 }
