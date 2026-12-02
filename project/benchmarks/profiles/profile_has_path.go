package profiles

// HasPath reports whether profile has path.
func (p Profile) HasPath() bool { return p.Path != "" }
