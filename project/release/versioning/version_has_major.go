package versioning

// HasMajor reports whether version has a positive major.
func (v Version) HasMajor() bool { return v.Major > 0 }
