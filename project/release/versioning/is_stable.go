package versioning

// IsStable reports whether version is non-zero major.
func (v Version) IsStable() bool { return v.Major > 0 }
