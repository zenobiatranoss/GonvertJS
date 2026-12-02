package profiles

// IsZero reports whether profile is zero.
func (p Profile) IsZero() bool { return p.Name == "" && p.Format == "" && p.Path == "" }
