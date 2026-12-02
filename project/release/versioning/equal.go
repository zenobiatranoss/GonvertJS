package versioning

// Equal reports whether versions are equal.
func (v Version) Equal(other Version) bool { return Compare(v, other) == 0 }
