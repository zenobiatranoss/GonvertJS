package versioning

// Less reports whether v is less than other.
func (v Version) Less(other Version) bool { return Compare(v, other) < 0 }
